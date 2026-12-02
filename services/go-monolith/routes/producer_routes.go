package routes

import (
	"net/http"

	"github.com/maxxpixels/go-monolith/internal/wire"
)

func registerProducerRoutes(r *http.ServeMux, c *wire.Container) {
	pc := c.ProducerController
	pvh2 := c.ProducerV2Handler

	// Admin Producer Management
	for _, pfx := range []string{"/admin/producers", "/api/admin/producers", "/api/v1/admin/producers"} {
		r.HandleFunc(pfx, pc.AdminProducers)
		r.HandleFunc(pfx+"/", pc.AdminProducers)
	}

	// Producer Portal Analytics & Content
	for _, p := range []string{"/producer/analytics/dashboard", "/api/producer/analytics/dashboard", "/api/v1/producer/analytics/dashboard"} {
		r.HandleFunc(p, pc.ProducerAnalytics)
	}
	for _, p := range []string{"/producer/content", "/api/producer/content", "/api/v1/producer/content", "/producer/content/", "/api/producer/content/", "/api/v1/producer/content/"} {
		r.HandleFunc(p, pc.ProducerContent)
	}

	// Producer Collect & Submissions (public OTP/Submit/Status/KYC) & v2 endpoints
	for _, p := range []string{"/producer/collect/", "/api/producer/collect/", "/api/v1/producer/collect/"} {
		r.HandleFunc(p, pc.ProducerCollect)
	}
	for _, p := range []string{"/producer/submit", "/api/producer/submit", "/api/v1/producer/submit"} {
		r.HandleFunc(p, pc.ProducerSubmit)
	}

	r.HandleFunc("/api/v1/producer/v2/create", pvh2.Create)
	r.HandleFunc("/api/producer/v2/create", pvh2.Create)
	r.HandleFunc("/producer/v2/create", pvh2.Create)
	r.HandleFunc("/api/v1/producer/v2/kyc", pvh2.UpdateKYC)
	r.HandleFunc("/api/producer/v2/kyc", pvh2.UpdateKYC)
	r.HandleFunc("/producer/v2/kyc", pvh2.UpdateKYC)
	r.HandleFunc("/api/v1/producer/v2/toggle", pvh2.ToggleStatus)
	r.HandleFunc("/api/producer/v2/toggle", pvh2.ToggleStatus)
	r.HandleFunc("/producer/v2/toggle", pvh2.ToggleStatus)
}
