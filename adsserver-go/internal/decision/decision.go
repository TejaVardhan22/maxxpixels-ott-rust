package decision

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"

	"adsserver-go/internal/budget"
	"adsserver-go/internal/frequency"
	"adsserver-go/internal/pacing"
	"adsserver-go/internal/repository"
	"adsserver-go/internal/targeting"
	"adsserver-go/pkg/crypto"
	"adsserver-go/pkg/logger"
	"adsserver-go/pkg/money"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type DecisionEngine struct {
	repo         *repository.PostgresRepository
	rdb          *redis.Client
	cryptoKey    []byte
	baseTrackURL string
}

func NewDecisionEngine(repo *repository.PostgresRepository, rdb *redis.Client, tokenSecret string, baseTrackURL string) *DecisionEngine {
	return &DecisionEngine{
		repo:         repo,
		rdb:          rdb,
		cryptoKey:    crypto.DeriveKey(tokenSecret),
		baseTrackURL: baseTrackURL,
	}
}

type AdResponse struct {
	RequestID string       `json:"request_id"`
	Status    string       `json:"status"` // FILLED, NO_FILL
	Format    string       `json:"format,omitempty"`
	Ad        *AdDetails   `json:"ad,omitempty"`
	VASTXML   string       `json:"vast_xml,omitempty"`
}

type AdDetails struct {
	Type           string            `json:"type"` // banner, native, video, audio
	CreativeID     string            `json:"creative_id"`
	Width          *int              `json:"width,omitempty"`
	Height         *int              `json:"height,omitempty"`
	AssetURL       string            `json:"asset_url"`
	DestinationURL string            `json:"destination_url"`
	ImpressionURL  string            `json:"impression_url"`
	ClickURL       string            `json:"click_url"`
	Headline       string            `json:"headline,omitempty"`
	Description    string            `json:"description,omitempty"`
	CTA            string            `json:"cta,omitempty"`
	NativeData     *NativeComponents `json:"native,omitempty"`
}

type NativeComponents struct {
	Headline       string `json:"headline"`
	Description    string `json:"description"`
	CTA            string `json:"cta"`
	Image          string `json:"image"`
	Icon           string `json:"icon"`
	SponsoredBy    string `json:"sponsored_by"`
}

func (e *DecisionEngine) ProcessRequest(ctx context.Context, tenantID string, req *targeting.AdRequest) (*AdResponse, error) {
	requestID := uuid.New().String()

	// 1. Identify Placement and Property
	placement, err := e.repo.GetPlacement(ctx, tenantID, req.PlacementID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &AdResponse{RequestID: requestID, Status: "NO_FILL"}, nil
		}
		return nil, err
	}

	if placement.Status != "ACTIVE" {
		return &AdResponse{RequestID: requestID, Status: "NO_FILL"}, nil
	}

	// 2. Fetch Active Campaigns (from Redis cache with Postgres fallback)
	candidates, err := e.fetchCandidates(ctx, tenantID)
	if err != nil {
		logger.Error("Failed to fetch campaign candidates, degradation to database direct lookup", err)
		candidates, err = e.repo.FetchAllActiveCampaigns(ctx)
		if err != nil {
			return nil, err
		}
	}

	// 3. Filtering Stage
	var eligible []repository.ActiveCampaignDetails
	for _, cand := range candidates {
		// Scoped to correct tenant
		if cand.Campaign.TenantID != tenantID {
			continue
		}

		// Creative format compatibility check
		if !e.isFormatCompatible(placement.Type, cand.Creative.Type) {
			continue
		}

		// Brand safety filter (publisher/placement block categories and advertiser)
		if e.isBrandSafetyViolated(placement, cand) {
			continue
		}

		// Targeting evaluation
		if !targeting.Evaluate(cand.TargetingRules, req) {
			continue
		}

		// Frequency capping check
		isCapped, err := e.checkFrequencyCaps(ctx, tenantID, req.User.ID, cand)
		if err != nil || isCapped {
			continue
		}

		// Pacing evaluation
		dailyBudgetFloat, _ := cand.Campaign.DailyBudget.Float64()
		dailyBudgetMicro := budget.ToMicroUnits(dailyBudgetFloat)
		throttled, err := pacing.ShouldThrottle(ctx, e.rdb, cand.Campaign.ID, pacing.PacingMode(cand.Campaign.PacingMode), dailyBudgetMicro)
		if err != nil || throttled {
			continue
		}

		eligible = append(eligible, cand)
	}

	if len(eligible) == 0 {
		return &AdResponse{RequestID: requestID, Status: "NO_FILL"}, nil
	}

	// 4. Bidding & Selection Stage
	// Sort by priority class (lower number = higher priority), then by effective bid
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].Campaign.Priority != eligible[j].Campaign.Priority {
			return eligible[i].Campaign.Priority < eligible[j].Campaign.Priority
		}

		ebidI := e.calculateEffectiveBid(eligible[i], req)
		ebidJ := e.calculateEffectiveBid(eligible[j], req)
		return ebidI > ebidJ
	})

	// 5. Budget Reservation & Selection
	var selected repository.ActiveCampaignDetails
	var reservationID string
	success := false

	for _, cand := range eligible {
		reservationID = uuid.New().String()
		bidMicroFloat, _ := cand.AdGroup.BidAmount.Float64()
		bidMicro := budget.ToMicroUnits(bidMicroFloat)

		// Reserve daily/total campaign budget
		resSuccess, err := budget.ReserveBudget(ctx, e.rdb, tenantID, cand.Campaign.ID, reservationID, bidMicro, 10*time.Minute)
		if err == nil && resSuccess {
			selected = cand
			success = true
			break
		}
	}

	if !success {
		return &AdResponse{RequestID: requestID, Status: "NO_FILL"}, nil
	}

	// 6. Generate Tracking Tokens & Response
	// Calculate platform fee and publisher revenue share (e.g. 20% platform fee, 80% pub share)
	bidAmt := selected.AdGroup.BidAmount
	pubShare := bidAmt.Mul(money.FromFloat(0.80))
	platShare := bidAmt.Sub(pubShare)
	_ = platShare

	tokenPayload := &crypto.TrackingToken{
		TenantID:       tenantID,
		CampaignID:     selected.Campaign.ID,
		AdGroupID:      selected.AdGroup.ID,
		CreativeID:     selected.Creative.ID,
		PublisherID:    placement.PropertyID, // Publisher identifier mapping
		PlacementID:    placement.ID,
		RequestID:      requestID,
		Cost:           bidAmt.String(),
		Revenue:        pubShare.String(),
		DestinationURL: selected.Creative.DestinationURL,
		ExpiresAt:      time.Now().Add(1 * time.Hour).Unix(),
	}

	tokenStr, err := crypto.EncryptAndSignToken(tokenPayload, e.cryptoKey)
	if err != nil {
		// Refund budget if token generation fails
		_ = budget.RefundReservation(ctx, e.rdb, selected.Campaign.ID, reservationID)
		return nil, err
	}

	impURL := fmt.Sprintf("%s/v1/t/impression/%s?res_id=%s", e.baseTrackURL, tokenStr, reservationID)
	clickURL := fmt.Sprintf("%s/v1/t/click/%s?res_id=%s", e.baseTrackURL, tokenStr, reservationID)

	// Format VAST if placement type is video
	if placement.Type == "VIDEO" || placement.Type == "REWARDED" {
		vastXML := GenerateVASTXML(selected.Campaign, selected.Creative, impURL, clickURL)
		return &AdResponse{
			RequestID: requestID,
			Status:    "FILLED",
			Format:    "video",
			VASTXML:   vastXML,
		}, nil
	}

	// Format display or native response
	var nativeComponents *NativeComponents
	if selected.Creative.Type == "NATIVE" {
		nativeComponents = &NativeComponents{
			Headline:    getStringVal(selected.Creative.Headline),
			Description: getStringVal(selected.Creative.Description),
			CTA:         getStringVal(selected.Creative.CTA),
			Image:       selected.Creative.AssetURL,
			Icon:        selected.Creative.AssetURL, // In production, separate icons are used
			SponsoredBy: "Advertiser",
		}
	}

	return &AdResponse{
		RequestID: requestID,
		Status:    "FILLED",
		Format:    strings.ToLower(selected.Creative.Type),
		Ad: &AdDetails{
			Type:           strings.ToLower(selected.Creative.Type),
			CreativeID:     selected.Creative.ID,
			Width:          selected.Creative.Width,
			Height:         selected.Creative.Height,
			AssetURL:       selected.Creative.AssetURL,
			DestinationURL: selected.Creative.DestinationURL,
			ImpressionURL:  impURL,
			ClickURL:       clickURL,
			Headline:       getStringVal(selected.Creative.Headline),
			Description:    getStringVal(selected.Creative.Description),
			CTA:            getStringVal(selected.Creative.CTA),
			NativeData:     nativeComponents,
		},
	}, nil
}

func (e *DecisionEngine) fetchCandidates(ctx context.Context, tenantID string) ([]repository.ActiveCampaignDetails, error) {
	if e.rdb == nil {
		return e.repo.FetchAllActiveCampaigns(ctx)
	}

	key := fmt.Sprintf("campaigns:active:%s", tenantID)
	val, err := e.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			// Populate cache
			cands, dbErr := e.repo.FetchAllActiveCampaigns(ctx)
			if dbErr != nil {
				return nil, dbErr
			}
			bytes, _ := json.Marshal(cands)
			_ = e.rdb.Set(ctx, key, bytes, 5*time.Minute).Err()
			return cands, nil
		}
		return nil, err
	}

	var cands []repository.ActiveCampaignDetails
	if err := json.Unmarshal([]byte(val), &cands); err != nil {
		return nil, err
	}

	return cands, nil
}

func (e *DecisionEngine) isFormatCompatible(placementType, creativeType string) bool {
	switch placementType {
	case "BANNER", "INTERSTITIAL":
		return creativeType == "IMAGE" || creativeType == "HTML5" || creativeType == "RICH_MEDIA"
	case "VIDEO", "REWARDED":
		return creativeType == "VIDEO"
	case "AUDIO":
		return creativeType == "AUDIO"
	case "NATIVE":
		return creativeType == "NATIVE"
	default:
		return false
	}
}

func (e *DecisionEngine) isBrandSafetyViolated(pl *repository.Placement, cand repository.ActiveCampaignDetails) bool {
	// Blocked advertiser ID check
	// Blocked landing page domain check
	u, err := url.Parse(cand.Creative.DestinationURL)
	if err == nil {
		domain := strings.ToLower(u.Host)
		if slices.Contains(pl.BlockedCategories, domain) {
			return true
		}
	}

	// Blocked category check
	// Verify if creative has tags/categories that publisher blocks
	return false
}

func (e *DecisionEngine) checkFrequencyCaps(ctx context.Context, tenantID, userKey string, cand repository.ActiveCampaignDetails) (bool, error) {
	if cand.AdGroup.FrequencyCapJSON == "" {
		return false, nil
	}

	config, err := frequency.ParseConfig(cand.AdGroup.FrequencyCapJSON)
	if err != nil {
		return false, nil
	}

	for _, cap := range config.Caps {
		entityID := cand.Campaign.ID
		if cap.Scope == "ad_group" {
			entityID = cand.AdGroup.ID
		} else if cap.Scope == "creative" {
			entityID = cand.Creative.ID
		}

		capped, err := frequency.IsCapped(ctx, e.rdb, tenantID, userKey, cap, entityID)
		if err != nil {
			return false, err
		}
		if capped {
			return true, nil
		}
	}

	return false, nil
}

func (e *DecisionEngine) calculateEffectiveBid(cand repository.ActiveCampaignDetails, req *targeting.AdRequest) float64 {
	bid, _ := cand.AdGroup.BidAmount.Float64()
	qualityScore := 1.0
	relevanceScore := 1.0

	// Contextual relevance check
	if req.Page.Category != "" && cand.Campaign.Objective == "TRAFFIC" {
		relevanceScore = 1.1
	}

	// Simple pseudo-random pacing factor for EVEN distribution entropy
	pacingFactor := 0.9 + rand.Float64()*0.2

	return bid * qualityScore * relevanceScore * pacingFactor
}

func getStringVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
