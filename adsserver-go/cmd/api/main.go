package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"adsserver-go/internal/analytics"
	"adsserver-go/internal/auth"
	"adsserver-go/internal/billing"
	"adsserver-go/internal/budget"
	"adsserver-go/internal/cache"
	"adsserver-go/internal/config"
	"adsserver-go/internal/conversion"
	"adsserver-go/internal/decision"
	"adsserver-go/internal/events"
	"adsserver-go/internal/middleware"
	"adsserver-go/internal/publisher"
	"adsserver-go/internal/repository"
	"adsserver-go/internal/reporting"
	"adsserver-go/internal/seed"
	"adsserver-go/internal/storage"
	"adsserver-go/internal/targeting"
	"adsserver-go/internal/tenant"
	"adsserver-go/internal/tracking"
	"adsserver-go/pkg/logger"
	"adsserver-go/pkg/response"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

func main() {
	logger.Init()
	logger.Info("Starting Antigravity Advertising Platform...")

	cfg := config.Load()

	// Connect to PostgreSQL
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	pgPool, err := repository.NewPostgresPool(ctx, cfg.PostgresURL)
	if err != nil {
		logger.Error("Postgres connection failed", err)
		panic(err)
	}
	defer pgPool.Close()
	logger.Info("Connected to PostgreSQL pool")

	// Connect to Redis
	redisClient, err := cache.NewRedisClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		logger.Error("Redis connection failed", err)
		panic(err)
	}
	logger.Info("Connected to Redis")

	// Connect to ClickHouse (degrades gracefully if missing)
	chConn, err := analytics.NewClickHouseClient(cfg.ClickHouseAddr, cfg.ClickHouseUser, cfg.ClickHousePassword, cfg.ClickHouseDB)
	if err != nil {
		logger.Warn("ClickHouse unavailable. Dashboard reporting will fall back to local mock data.", "error", err.Error())
	} else {
		logger.Info("Connected to ClickHouse")
	}

	// Conditional Seeding Check
	if os.Getenv("SEED_DB") == "true" {
		logger.Info("SEED_DB=true detected. Seeding Postgres and ClickHouse...")
		if err := seed.Run(ctx, pgPool, chConn); err != nil {
			logger.Error("Database migration and seeding failed", err)
		} else {
			logger.Info("Database migration and seeding succeeded.")
		}
	}

	// Setup Repositories and Services
	repo := repository.NewPostgresRepository(pgPool)
	kafkaProd := events.NewKafkaProducer(strings.Split(cfg.RedpandaBrokers, ","))
	defer kafkaProd.Close()
	var producer events.Producer = kafkaProd

	// Decision Engine Setup
	baseTrackURL := cfg.BaseTrackURL
	decisionEngine := decision.NewDecisionEngine(repo, redisClient, cfg.TokenSecret, baseTrackURL)

	// Tracking Server Setup
	trackingServer := tracking.NewTrackingServer(repo, redisClient, producer, cfg.TokenSecret)

	// Conversion Server Setup
	conversionServer := conversion.NewConversionServer(repo, chConn, producer)

	// Billing Server Setup
	billingServer := billing.NewBillingServer(repo)

	// Publisher SDK Setup
	sdkServer := publisher.NewSDKServer(baseTrackURL)

	// Routing Configuration
	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.CORSMiddleware)

	// Health APIs
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})
	r.Get("/health/live", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("LIVE"))
	})
	r.Get("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		if err := pgPool.Ping(r.Context()); err != nil {
			http.Error(w, "Postgres down", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("READY"))
	})

	// Dynamic SDK Files
	r.Get("/pixel.js", conversionServer.ServePixelJS)
	r.Get("/ads.js", sdkServer.ServeSDKJS)

	// Support both /v1 and /api/v1 prefixes
	setupAPIRoutes := func(public chi.Router) {
		// Ad served path
		public.Post("/ad/request", func(w http.ResponseWriter, r *http.Request) {
			var adReq targeting.AdRequest
			if err := json.NewDecoder(r.Body).Decode(&adReq); err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request payload")
				return
			}
			
			tenantID := r.Header.Get("X-Tenant-ID")
			if tenantID == "" {
				tenantID = r.URL.Query().Get("tenant_id")
			}

			// Track Ad request in background outbox
			reqEvent := analytics.Event{
				EventID:     uuid.New().String(),
				Timestamp:   time.Now(),
				EventName:   "AD_REQUEST",
				TenantID:    tenantID,
				PublisherID: adReq.PublisherID,
				PlacementID: adReq.PlacementID,
				Format:      fmt.Sprintf("%v", adReq.Formats),
				FraudStatus: "VALID",
			}
			_ = producer.Publish(r.Context(), "ads.events", reqEvent)

			resp, err := decisionEngine.ProcessRequest(r.Context(), tenantID, &adReq)
			if err != nil {
				logger.Error("Ad serving decision failure", err)
				response.Error(w, http.StatusInternalServerError, "Decision engine failed")
				return
			}

			// Log Fill/No-fill status
			if resp.Status == "FILLED" {
				reqEvent.EventName = "AD_FILL"
			} else {
				reqEvent.EventName = "AD_NO_FILL"
			}
			reqEvent.EventID = uuid.New().String()
			_ = producer.Publish(r.Context(), "ads.events", reqEvent)

			// Check VAST response vs Standard JSON
			if resp.VASTXML != "" {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(resp.VASTXML))
				return
			}

			response.JSON(w, http.StatusOK, resp)
		})

		// Tracking endpoints
		public.Get("/t/impression/{token}", trackingServer.TrackImpression)
		public.Get("/t/click/{token}", trackingServer.TrackClick)

		// Pixel Conversions
		public.Post("/conversions", conversionServer.TrackBrowserConversion)

		// Registration Route
		public.Post("/auth/register", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Name         string `json:"name"`
				Email        string `json:"email"`
				Organization string `json:"organization"`
				Password     string `json:"password"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid payload")
				return
			}

			// Validate required fields
			if req.Name == "" || req.Email == "" || req.Organization == "" || req.Password == "" {
				response.Error(w, http.StatusBadRequest, "name, email, organization, and password are required")
				return
			}
			if len(req.Password) < 6 {
				response.Error(w, http.StatusBadRequest, "password must be at least 6 characters")
				return
			}

			// Check if email already registered
			if existing, _ := repo.GetUserByEmail(r.Context(), req.Email); existing != nil {
				response.Error(w, http.StatusConflict, "An account with this email address already exists")
				return
			}

			// 1. Create Tenant
			t, err := repo.CreateTenant(r.Context(), req.Organization)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}

			// 2. Hash Password and Create User
			pwdHash, err := auth.HashPassword(req.Password)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			u, err := repo.CreateUser(r.Context(), t.ID, req.Email, pwdHash, "TENANT_ADMIN")
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}

			// 3. Create Advertiser
			adv := &repository.Advertiser{
				TenantID:     t.ID,
				Name:         req.Organization,
				LegalName:    req.Organization + " LLC",
				Status:       "ACTIVE",
				BillingEmail: req.Email,
				Timezone:     "UTC",
				Currency:     "USD",
			}
			advCreated, err := repo.CreateAdvertiser(r.Context(), adv)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}

			// 4. Create Wallet
			_, err = repo.CreateWallet(r.Context(), t.ID, advCreated.ID, "USD")
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}

			// 5. Generate token
			token, err := auth.GenerateToken(u.ID, t.ID, auth.Role(u.Role), cfg.JWTSecret, 24*time.Hour)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Token sign failed")
				return
			}

			response.JSON(w, http.StatusCreated, map[string]string{
				"token": token,
				"role":  u.Role,
			})
		})

		// Authentication Route
		public.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
			var creds struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid payload")
				return
			}

			u, err := repo.GetUserByEmail(r.Context(), creds.Email)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid credentials")
				return
			}

			if !auth.CheckPasswordHash(creds.Password, u.PasswordHash) {
				response.Error(w, http.StatusUnauthorized, "Invalid credentials")
				return
			}

			token, err := auth.GenerateToken(u.ID, u.TenantID, auth.Role(u.Role), cfg.JWTSecret, 24*time.Hour)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Token sign failed")
				return
			}

			response.JSON(w, http.StatusOK, map[string]string{
				"token": token,
				"role":  u.Role,
			})
		})

		// Authenticated Admin Routes
		public.Group(func(admin chi.Router) {
			admin.Use(middleware.AuthMiddleware(cfg.JWTSecret))

			admin.Post("/tenants", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Name string `json:"name"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			t, err := repo.CreateTenant(r.Context(), req.Name)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, t)
		})

		admin.Post("/v1/users", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				TenantID string `json:"tenant_id"`
				Email    string `json:"email"`
				Password string `json:"password"`
				Role     string `json:"role"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			pwdHash, _ := auth.HashPassword(req.Password)
			u, err := repo.CreateUser(r.Context(), req.TenantID, req.Email, pwdHash, req.Role)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, u)
		})

		admin.Post("/v1/advertisers", func(w http.ResponseWriter, r *http.Request) {
			var a repository.Advertiser
			_ = json.NewDecoder(r.Body).Decode(&a)
			a.TenantID = tenant.GetTenantID(r.Context())
			a.Status = "ACTIVE"
			res, err := repo.CreateAdvertiser(r.Context(), &a)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, res)
		})

		admin.Get("/v1/advertisers", func(w http.ResponseWriter, r *http.Request) {
			tenantID := tenant.GetTenantID(r.Context())
			rows, err := pgPool.Query(r.Context(), "SELECT id, tenant_id, name, legal_name, status, industry, website, billing_email, timezone, currency FROM advertisers WHERE tenant_id = $1", tenantID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			defer rows.Close()

			var list []repository.Advertiser
			for rows.Next() {
				var a repository.Advertiser
				err := rows.Scan(
					&a.ID, &a.TenantID, &a.Name, &a.LegalName, &a.Status, &a.Industry, &a.Website, &a.BillingEmail, &a.Timezone, &a.Currency,
				)
				if err == nil {
					list = append(list, a)
				}
			}
			response.JSON(w, http.StatusOK, list)
		})

		admin.Post("/v1/publishers", func(w http.ResponseWriter, r *http.Request) {
			var p repository.Publisher
			_ = json.NewDecoder(r.Body).Decode(&p)
			p.TenantID = tenant.GetTenantID(r.Context())
			p.Status = "ACTIVE"
			res, err := repo.CreatePublisher(r.Context(), &p)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, res)
		})

		admin.Post("/v1/placements", func(w http.ResponseWriter, r *http.Request) {
			var pl repository.Placement
			_ = json.NewDecoder(r.Body).Decode(&pl)
			pl.TenantID = tenant.GetTenantID(r.Context())
			pl.Status = "ACTIVE"
			res, err := repo.CreatePlacement(r.Context(), &pl)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, res)
		})

		admin.Post("/v1/campaigns", func(w http.ResponseWriter, r *http.Request) {
			var c repository.Campaign
			_ = json.NewDecoder(r.Body).Decode(&c)
			c.TenantID = tenant.GetTenantID(r.Context())
			c.Status = "APPROVED" // Auto-approve for simplified MVP
			res, err := repo.CreateCampaign(r.Context(), &c)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}

			// Sync remaining budget inside Redis
			dailyBudgetFloat, _ := c.DailyBudget.Float64()
			budgetMicro := budget.ToMicroUnits(dailyBudgetFloat)
			limitKey := fmt.Sprintf("budget:limit:campaign:%s", c.ID)
			_ = redisClient.Set(r.Context(), limitKey, budgetMicro, 0).Err()

			response.JSON(w, http.StatusCreated, res)
		})

		admin.Get("/v1/campaigns", func(w http.ResponseWriter, r *http.Request) {
			tenantID := tenant.GetTenantID(r.Context())
			list, err := repo.ListCampaigns(r.Context(), tenantID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusOK, list)
		})

		admin.Post("/v1/adgroups", func(w http.ResponseWriter, r *http.Request) {
			var ag repository.AdGroup
			_ = json.NewDecoder(r.Body).Decode(&ag)
			ag.TenantID = tenant.GetTenantID(r.Context())
			ag.Status = "ACTIVE"
			res, err := repo.CreateAdGroup(r.Context(), &ag)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, res)
		})

		admin.Post("/v1/creatives", func(w http.ResponseWriter, r *http.Request) {
			var cr repository.Creative
			_ = json.NewDecoder(r.Body).Decode(&cr)
			cr.TenantID = tenant.GetTenantID(r.Context())
			cr.Status = "ACTIVE"
			cr.ApprovalStatus = "APPROVED"
			res, err := repo.CreateCreative(r.Context(), &cr)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, res)
		})

		admin.Post("/v1/creatives/upload", func(w http.ResponseWriter, r *http.Request) {
			// Limit upload to 32MB
			r.ParseMultipartForm(32 << 20)

			file, header, err := r.FormFile("file")
			if err != nil {
				response.Error(w, http.StatusBadRequest, "Missing or invalid file field in form data")
				return
			}
			defer file.Close()

			fileBytes, err := io.ReadAll(file)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to read uploaded file")
				return
			}

			// Generate unique filename
			ext := filepath.Ext(header.Filename)
			if ext == "" {
				ext = ".png"
			}
			uniqueFileName := fmt.Sprintf("cr_%s%s", uuid.New().String(), ext)
			contentType := header.Header.Get("Content-Type")
			if contentType == "" {
				contentType = "application/octet-stream"
			}

			storageSvc := storage.NewStorageService(cfg)
			assetURL, err := storageSvc.Upload(r.Context(), uniqueFileName, contentType, fileBytes)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, "S3 Upload failed: "+err.Error())
				return
			}

			response.JSON(w, http.StatusOK, map[string]string{
				"asset_url": assetURL,
				"filename":  uniqueFileName,
			})
		})

		admin.Get("/v1/creatives", func(w http.ResponseWriter, r *http.Request) {
			tenantID := tenant.GetTenantID(r.Context())
			list, err := repo.ListCreatives(r.Context(), tenantID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusOK, list)
		})

		admin.Post("/v1/creatives/link", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				AdGroupID  string `json:"ad_group_id"`
				CreativeID string `json:"creative_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			err := repo.LinkCreativeToAdGroup(r.Context(), req.AdGroupID, req.CreativeID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusOK, map[string]string{"status": "LINKED"})
		})

		admin.Post("/v1/targeting", func(w http.ResponseWriter, r *http.Request) {
			var tr repository.TargetingRule
			_ = json.NewDecoder(r.Body).Decode(&tr)
			tr.TenantID = tenant.GetTenantID(r.Context())
			res, err := repo.CreateTargetingRule(r.Context(), &tr)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusCreated, res)
		})

		// Billing endpoints
		admin.Post("/v1/billing/deposit", billingServer.HandleDeposit)
		admin.Get("/v1/billing/balance", billingServer.HandleGetBalance)

		// Analytics Report endpoint
		admin.Get("/v1/reports", func(w http.ResponseWriter, r *http.Request) {
			tenantID := tenant.GetTenantID(r.Context())
			startDate, _ := time.Parse(time.RFC3339, r.URL.Query().Get("start_date"))
			endDate, _ := time.Parse(time.RFC3339, r.URL.Query().Get("end_date"))

			if startDate.IsZero() {
				startDate = time.Now().AddDate(0, 0, -30)
			}
			if endDate.IsZero() {
				endDate = time.Now()
			}

			filter := reporting.Filter{
				TenantID:     tenantID,
				StartDate:    startDate,
				EndDate:      endDate,
				CampaignID:   r.URL.Query().Get("campaign_id"),
				PublisherID:  r.URL.Query().Get("publisher_id"),
				AdvertiserID: r.URL.Query().Get("advertiser_id"),
			}

			m, err := reporting.FetchReport(r.Context(), chConn, filter)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}
			response.JSON(w, http.StatusOK, m)
		})

		// Cache warm-up endpoint
		admin.Post("/cache/warm", func(w http.ResponseWriter, r *http.Request) {
			tenantID := tenant.GetTenantID(r.Context())
			cands, err := repo.FetchAllActiveCampaigns(r.Context())
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}

			key := fmt.Sprintf("campaigns:active:%s", tenantID)
			bytes, _ := json.Marshal(cands)
			err = redisClient.Set(r.Context(), key, bytes, 30*time.Minute).Err()
			if err != nil {
				response.Error(w, http.StatusInternalServerError, err.Error())
				return
			}

			response.JSON(w, http.StatusOK, map[string]string{"status": "WARMED", "campaigns_cached": fmt.Sprintf("%d", len(cands))})
		})
	})
}

	r.Route("/v1", setupAPIRoutes)
	r.Route("/api/v1", setupAPIRoutes)

	// Serve built frontends
	serveSPA(r, "/admin", "./web/admin-dashboard/dist")
	serveSPA(r, "/owners", "./web/ads-owners/dist")

	// Server Start
	logger.Info("Antigravity Server running on port " + cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		logger.Error("Http server failed", err)
	}
}

func serveSPA(router *chi.Mux, prefix string, publicDir string) {
	fs := http.FileServer(http.Dir(publicDir))
	router.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		fs.ServeHTTP(w, r)
	})
	router.HandleFunc(prefix+"/*", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		// If path doesn't contain a dot (meaning it's a subroute like /admin/campaigns, not a static file like /admin/assets/index.js)
		if !strings.Contains(path[strings.LastIndex(path, "/"):], ".") {
			http.ServeFile(w, r, publicDir+"/index.html")
			return
		}
		// Otherwise serve static file
		// Strip the prefix to match FileServer requirements
		r.URL.Path = strings.TrimPrefix(path, prefix)
		fs.ServeHTTP(w, r)
	})
}
