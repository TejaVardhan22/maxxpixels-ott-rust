package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"adsserver-go/internal/auth"
	"adsserver-go/internal/billing"
	"adsserver-go/internal/config"
	"adsserver-go/internal/decision"
	"adsserver-go/internal/events"
	"adsserver-go/internal/middleware"
	"adsserver-go/internal/publisher"
	"adsserver-go/internal/repository"
	"adsserver-go/internal/targeting"
	"adsserver-go/internal/tracking"
	"adsserver-go/pkg/crypto"

	"github.com/go-chi/chi/v5"
)

func TestE2EIntegrationFlow(t *testing.T) {
	cfg := config.Load()
	if cfg.PostgresURL == "" {
		t.Skip("Postgres connection URL is empty. Skipping E2E test.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 1. Setup PG Pool
	pgPool, err := repository.NewPostgresPool(ctx, cfg.PostgresURL)
	if err != nil {
		t.Fatalf("Failed to connect to Postgres: %v", err)
	}
	defer pgPool.Close()

	repo := repository.NewPostgresRepository(pgPool)

	// Clean database for fresh E2E run
	_, _ = pgPool.Exec(ctx, "DELETE FROM tenants WHERE name = $1", "E2E Test Tenant")

	// 2. Seed Test Tenant and User directly
	tenantObj, err := repo.CreateTenant(ctx, "E2E Test Tenant")
	if err != nil {
		t.Fatalf("Failed to create tenant: %v", err)
	}

	pwdHash, _ := auth.HashPassword("e2etestpassword")
	userObj, err := repo.CreateUser(ctx, tenantObj.ID, "e2e_user@example.com", pwdHash, "TENANT_ADMIN")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// 3. Create HTTP router mimicking main.go API setup
	r := chi.NewRouter()
	r.Use(middleware.CORSMiddleware)

	producer := events.NewMemoryProducer()
	decisionEngine := decision.NewDecisionEngine(repo, nil, cfg.TokenSecret, "http://localhost:18085")
	trackingServer := tracking.NewTrackingServer(repo, nil, producer, cfg.TokenSecret)
	billingServer := billing.NewBillingServer(repo)
	sdkServer := publisher.NewSDKServer("http://localhost:18085")

	r.Get("/ads.js", sdkServer.ServeSDKJS)

	r.Route("/v1", func(public chi.Router) {
		public.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
			var creds struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			_ = json.NewDecoder(r.Body).Decode(&creds)

			if creds.Email != userObj.Email || !auth.CheckPasswordHash(creds.Password, pwdHash) {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			token, _ := auth.GenerateToken(userObj.ID, tenantObj.ID, auth.Role(userObj.Role), cfg.JWTSecret, 1*time.Hour)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{
				"token": token,
				"role":  userObj.Role,
			})
		})

		// Ad Request (Public API)
		public.Post("/ad/request", func(w http.ResponseWriter, r *http.Request) {
			var reqContext targeting.AdRequest
			if err := json.NewDecoder(r.Body).Decode(&reqContext); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			
			resp, err := decisionEngine.ProcessRequest(r.Context(), tenantObj.ID, &reqContext)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		})

		// Tracking endpoints
		public.Get("/t/impression/{token}", trackingServer.TrackImpression)
		public.Get("/t/click/{token}", trackingServer.TrackClick)
	})

	r.Group(func(admin chi.Router) {
		admin.Use(middleware.AuthMiddleware(cfg.JWTSecret))

		admin.Post("/v1/advertisers", func(w http.ResponseWriter, r *http.Request) {
			var a repository.Advertiser
			_ = json.NewDecoder(r.Body).Decode(&a)
			a.TenantID = tenantObj.ID
			a.Status = "ACTIVE"
			res, err := repo.CreateAdvertiser(r.Context(), &a)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(res)
		})

		admin.Post("/v1/publishers", func(w http.ResponseWriter, r *http.Request) {
			var p repository.Publisher
			_ = json.NewDecoder(r.Body).Decode(&p)
			p.TenantID = tenantObj.ID
			p.Status = "ACTIVE"
			res, err := repo.CreatePublisher(r.Context(), &p)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(res)
		})

		admin.Post("/v1/placements", func(w http.ResponseWriter, r *http.Request) {
			var pl repository.Placement
			_ = json.NewDecoder(r.Body).Decode(&pl)
			pl.TenantID = tenantObj.ID
			pl.Status = "ACTIVE"
			res, err := repo.CreatePlacement(r.Context(), &pl)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(res)
		})

		admin.Post("/v1/campaigns", func(w http.ResponseWriter, r *http.Request) {
			var c repository.Campaign
			_ = json.NewDecoder(r.Body).Decode(&c)
			c.TenantID = tenantObj.ID
			c.Status = "APPROVED"
			res, err := repo.CreateCampaign(r.Context(), &c)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(res)
		})

		admin.Post("/v1/adgroups", func(w http.ResponseWriter, r *http.Request) {
			var ag repository.AdGroup
			_ = json.NewDecoder(r.Body).Decode(&ag)
			ag.TenantID = tenantObj.ID
			ag.Status = "ACTIVE"
			res, err := repo.CreateAdGroup(r.Context(), &ag)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(res)
		})

		admin.Post("/v1/creatives", func(w http.ResponseWriter, r *http.Request) {
			var cr repository.Creative
			_ = json.NewDecoder(r.Body).Decode(&cr)
			cr.TenantID = tenantObj.ID
			cr.Status = "ACTIVE"
			cr.ApprovalStatus = "APPROVED"
			res, err := repo.CreateCreative(r.Context(), &cr)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(res)
		})

		admin.Post("/v1/creatives/link", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				AdGroupID  string `json:"ad_group_id"`
				CreativeID string `json:"creative_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			err := repo.LinkCreativeToAdGroup(r.Context(), req.AdGroupID, req.CreativeID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Write([]byte(`{"status":"LINKED"}`))
		})

		admin.Post("/v1/billing/deposit", billingServer.HandleDeposit)
		admin.Get("/v1/billing/balance", billingServer.HandleGetBalance)
	})

	testServer := httptest.NewServer(r)
	defer testServer.Close()

	// 4. Test Login API endpoint
	loginPayload := `{"email":"e2e_user@example.com","password":"e2etestpassword"}`
	resp, err := http.Post(testServer.URL+"/v1/auth/login", "application/json", strings.NewReader(loginPayload))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("Login endpoint failed: %v", err)
	}

	var authRes struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&authRes)
	jwtToken := authRes.Token

	// Helper to send authorized POST requests
	sendAuthPost := func(path string, payload interface{}) *http.Response {
		bodyBytes, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", testServer.URL+path, bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+jwtToken)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Authorized POST to %s failed: %v", path, err)
		}
		return res
	}

	// 5. Create Advertiser
	adv := repository.Advertiser{
		Name:         "E2E Advertiser",
		LegalName:    "E2E Advertiser LLC",
		BillingEmail: "e2e_adv@example.com",
	}
	resAdv := sendAuthPost("/v1/advertisers", adv)
	if resAdv.StatusCode != http.StatusCreated {
		t.Fatalf("Create advertiser failed with code: %d", resAdv.StatusCode)
	}
	var advertiser repository.Advertiser
	_ = json.NewDecoder(resAdv.Body).Decode(&advertiser)

	// 6. Create Publisher
	pub := repository.Publisher{
		Name:         "E2E Publisher",
		BillingEmail: "e2e_pub@example.com",
	}
	resPub := sendAuthPost("/v1/publishers", pub)
	if resPub.StatusCode != http.StatusCreated {
		t.Fatalf("Create publisher failed with code: %d", resPub.StatusCode)
	}
	var publisher repository.Publisher
	_ = json.NewDecoder(resPub.Body).Decode(&publisher)

	// 7. Seed Property directly (since no public API exists for properties)
	prop, err := repo.CreateProperty(ctx, &repository.Property{
		PublisherID:        publisher.ID,
		TenantID:           tenantObj.ID,
		Name:               "E2E Property Site",
		Type:               "WEBSITE",
		DomainOrBundle:     "example.com",
		VerificationStatus: "VERIFIED",
		Status:             "ACTIVE",
	})
	if err != nil {
		t.Fatalf("Failed to seed property in database: %v", err)
	}

	// 8. Create Placement
	pl := repository.Placement{
		PropertyID: prop.ID,
		Name:       "E2E Placement Banner",
		Type:       "BANNER",
		Currency:   "USD",
	}
	resPl := sendAuthPost("/v1/placements", pl)
	if resPl.StatusCode != http.StatusCreated {
		t.Fatalf("Create placement failed with code: %d", resPl.StatusCode)
	}
	var placement repository.Placement
	_ = json.NewDecoder(resPl.Body).Decode(&placement)

	// 9. Create Campaign
	camp := repository.Campaign{
		AdvertiserID: advertiser.ID,
		Name:         "E2E Campaign Summer",
		Objective:    "Conversions",
		Currency:     "USD",
		StartAt:      time.Now().Add(-1 * time.Hour),
		EndAt:        time.Now().Add(30 * 24 * time.Hour),
	}
	resCamp := sendAuthPost("/v1/campaigns", camp)
	if resCamp.StatusCode != http.StatusCreated {
		t.Fatalf("Create campaign failed with code: %d", resCamp.StatusCode)
	}
	var campaign repository.Campaign
	_ = json.NewDecoder(resCamp.Body).Decode(&campaign)

	// 10. Create AdGroup
	ag := repository.AdGroup{
		CampaignID:       campaign.ID,
		Name:             "E2E AdGroup Banner 300x250",
		FrequencyCapJSON: "{}",
		StartAt:          time.Now(),
		EndAt:            time.Now().Add(30 * 24 * time.Hour),
	}
	resAg := sendAuthPost("/v1/adgroups", ag)
	if resAg.StatusCode != http.StatusCreated {
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(resAg.Body)
		t.Fatalf("Create ad group failed with code: %d, body: %s", resAg.StatusCode, buf.String())
	}
	var adGroup repository.AdGroup
	_ = json.NewDecoder(resAg.Body).Decode(&adGroup)

	// 11. Create Creative
	cr := repository.Creative{
		AdvertiserID:   advertiser.ID,
		Name:           "E2E Air Max Image Creative",
		Type:           "IMAGE",
		AssetURL:       "https://example.com/nike.jpg",
		DestinationURL: "https://nike.com",
	}
	resCr := sendAuthPost("/v1/creatives", cr)
	if resCr.StatusCode != http.StatusCreated {
		t.Fatalf("Create creative failed with code: %d", resCr.StatusCode)
	}
	var creative repository.Creative
	_ = json.NewDecoder(resCr.Body).Decode(&creative)

	// 12. Link Creative to AdGroup
	linkReq := map[string]string{
		"ad_group_id":  adGroup.ID,
		"creative_id": creative.ID,
	}
	resLink := sendAuthPost("/v1/creatives/link", linkReq)
	if resLink.StatusCode != http.StatusOK {
		t.Fatalf("Link creative to adgroup failed with code: %d", resLink.StatusCode)
	}

	// 13. Perform Wallet Deposit
	depositReq := map[string]interface{}{
		"advertiser_id":   advertiser.ID,
		"amount":          10000.0,
		"currency":        "USD",
		"idempotency_key": "e2e_dep_key_9988",
	}
	resDep := sendAuthPost("/v1/billing/deposit", depositReq)
	if resDep.StatusCode != http.StatusOK {
		t.Fatalf("Deposit failed with code: %d", resDep.StatusCode)
	}

	// 14. Get Balance Check
	reqBal, _ := http.NewRequest("GET", testServer.URL+"/v1/billing/balance?advertiser_id="+advertiser.ID, nil)
	reqBal.Header.Set("Authorization", "Bearer "+jwtToken)
	resBal, err := http.DefaultClient.Do(reqBal)
	if err != nil || resBal.StatusCode != http.StatusOK {
		t.Fatalf("Get Balance failed: %v", err)
	}
	
	// Read and parse balance
	bufBal := new(bytes.Buffer)
	_, _ = bufBal.ReadFrom(resBal.Body)
	t.Logf("Balance raw response: %s", bufBal.String())
	
	var balRes struct {
		Success bool `json:"success"`
		Data    struct {
			Balance string `json:"balance"`
		} `json:"data"`
	}
	_ = json.Unmarshal(bufBal.Bytes(), &balRes)
	if !strings.Contains(balRes.Data.Balance, "10000") {
		t.Errorf("Expected wallet balance 10000, got: %s", balRes.Data.Balance)
	}

	// 15. Send Ad Request
	adRequestPayload := map[string]interface{}{
		"publisher_id": publisher.ID,
		"placement_id": placement.ID,
		"formats":      []string{"banner"},
	}
	adBodyBytes, _ := json.Marshal(adRequestPayload)
	reqAd, _ := http.NewRequest("POST", testServer.URL+"/v1/ad/request", bytes.NewReader(adBodyBytes))
	reqAd.Header.Set("X-Tenant-ID", tenantObj.ID)
	resAd, err := http.DefaultClient.Do(reqAd)
	if err != nil || resAd.StatusCode != http.StatusOK {
		t.Fatalf("Ad request failed: %v", err)
	}

	var adResponse decision.AdResponse
	_ = json.NewDecoder(resAd.Body).Decode(&adResponse)

	// Verify filled status
	if adResponse.Status != "FILLED" {
		t.Errorf("Ad response status was: %s, expected: FILLED", adResponse.Status)
	}

	// 16. Test Decryption and Verification of short-lived tracking token
	secret := cfg.TokenSecret
	key := crypto.DeriveKey(secret)
	origToken := &crypto.TrackingToken{
		TenantID:       tenantObj.ID,
		CampaignID:     campaign.ID,
		AdGroupID:      adGroup.ID,
		CreativeID:     creative.ID,
		DestinationURL: creative.DestinationURL,
		Cost:           "0.0500",
		ExpiresAt:      time.Now().Add(1 * time.Hour).Unix(),
	}

	tokenStr, err := crypto.EncryptAndSignToken(origToken, key)
	if err != nil {
		t.Fatalf("Failed to encrypt token: %v", err)
	}

	// Request Track Impression
	reqImp, _ := http.NewRequest("GET", testServer.URL+"/v1/t/impression/"+tokenStr, nil)
	resImp, err := http.DefaultClient.Do(reqImp)
	if err != nil || resImp.StatusCode != http.StatusOK {
		t.Errorf("Impression tracking failed: %v", err)
	}

	// Request Track Click (using a no-redirect HTTP client)
	noRedirectClient := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	reqClick, _ := http.NewRequest("GET", testServer.URL+"/v1/t/click/"+tokenStr, nil)
	resClick, err := noRedirectClient.Do(reqClick)
	if err != nil || resClick.StatusCode != http.StatusFound {
		t.Errorf("Click tracking failed, expected 302 redirect, got code: %d", resClick.StatusCode)
	}
}
