package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/service"
)

// ProducerController handles Admin producer management and Producer Portal APIs.
type ProducerController struct {
	svc       *service.ProducerDomainService
	jwtSecret string
}

// NewProducerController creates a ProducerController.
func NewProducerController(svc *service.ProducerDomainService, jwtSecret string) *ProducerController {
	return &ProducerController{svc: svc, jwtSecret: jwtSecret}
}

func (c *ProducerController) AdminProducers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/producers", "api/admin/producers", "admin/producers")

	if len(parts) >= 1 && parts[0] == "onboardings" {
		if len(parts) == 1 && r.Method == http.MethodGet {
			resp, err := c.svc.ListProducers(ctx)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, resp)
			return
		}
		if len(parts) == 3 && parts[2] == "review" && r.Method == http.MethodPost {
			id, _ := strconv.ParseInt(parts[1], 10, 64)
			body, _ := DecodeJSONMap(r, true)
			statusVal, _ := body["status"].(string)
			actionVal, _ := body["action"].(string)
			reason, _ := body["reason"].(string)
			approve := !strings.EqualFold(statusVal, "REJECTED") && !strings.EqualFold(actionVal, "REJECT")
			resp, err := c.svc.SetProducerApprovalWithReason(ctx, id, approve, reason)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, resp)
			return
		}
	}

	if len(parts) == 2 && parts[1] == "content" && r.Method == http.MethodGet {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		resp, err := c.svc.ListProducerContent(ctx, id)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}

	if len(parts) == 2 && r.Method == http.MethodPost {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		action := parts[1]
		if action == "approve" || action == "reject" {
			body, _ := DecodeJSONMap(r, true)
			reason, _ := body["reason"].(string)
			resp, err := c.svc.SetProducerApprovalWithReason(ctx, id, action == "approve", reason)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, resp)
			return
		}
		if action == "reset-password" {
			body, _ := DecodeJSONMap(r, true)
			newPw, _ := body["newPassword"].(string)
			resp, err := c.svc.ResetProducerPassword(ctx, id, newPw)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, resp)
			return
		}
	}

	if len(parts) == 1 && parts[0] != "" && parts[0] != "onboard" && r.Method == http.MethodGet {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		resp, err := c.svc.GetProducer(ctx, id)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}

	if len(parts) == 1 && parts[0] != "" && parts[0] != "onboard" && (r.Method == http.MethodPut || r.Method == http.MethodPatch) {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		resp, svcErr := c.svc.UpdateProducerDetails(ctx, id, body)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, resp)
		return
	}

	if len(parts) == 1 && parts[0] == "onboard" && r.Method == http.MethodPost {
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		resp, svcErr := c.svc.OnboardProducer(ctx, body)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, resp)
		return
	}

	if r.Method == http.MethodGet {
		resp, err := c.svc.ListProducers(ctx)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}

	WriteJSON(w, map[string]interface{}{"status": "ok"})
}

func (c *ProducerController) ProducerAnalytics(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	selectedID, _ := strconv.ParseInt(r.URL.Query().Get("contentId"), 10, 64)
	resp, err := c.svc.GetProducerPortalAnalytics(r.Context(), uid, selectedID)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *ProducerController) ProducerContent(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	_, parts := StripPrefixes(r.URL.Path, "api/v1/producer/content", "api/producer/content", "producer/content")
	var contentID int64
	if len(parts) >= 1 && parts[0] != "" {
		contentID, _ = strconv.ParseInt(parts[0], 10, 64)
	}
	resp, err := c.svc.GetProducerPortalContent(r.Context(), uid, contentID)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *ProducerController) AdminContentSubmissions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/content/submissions", "api/admin/content/submissions", "admin/content/submissions")
	if len(parts) == 1 && parts[0] == "pending-count" && r.Method == http.MethodGet {
		count, err := c.svc.CountPendingSubmissions(ctx)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		WriteJSON(w, map[string]interface{}{"count": count})
		return
	}
	if len(parts) == 2 && parts[1] == "review" && r.Method == http.MethodPost {
		id, _ := strconv.ParseInt(parts[0], 10, 64)
		body, _ := DecodeJSONMap(r, true)
		statusVal, _ := body["status"].(string)
		actionVal, _ := body["action"].(string)
		reason, _ := body["reason"].(string)
		approve := !strings.EqualFold(statusVal, "REJECTED") && !strings.EqualFold(actionVal, "REJECT")
		resp, err := c.svc.ReviewContentSubmission(ctx, id, approve, reason)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}
	if r.Method == http.MethodGet {
		resp, err := c.svc.ListContentSubmissions(ctx, r.URL.Query().Get("status"))
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
		return
	}
	WriteErrorJSON(w, http.StatusNotFound, "not found")
}

func (c *ProducerController) ProducerSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		WriteErrorJSON(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	body, _ := DecodeJSONMap(r, true)
	if err := validateProducerCaptcha(r, body); err != nil {
		WriteServiceError(w, err)
		return
	}
	resp, err := c.svc.CollectSubmit(r.Context(), body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *ProducerController) ProducerCollect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/producer/collect", "api/producer/collect", "producer/collect")
	if len(parts) == 0 {
		WriteErrorJSON(w, http.StatusNotFound, "not found")
		return
	}
	switch {
	case parts[0] == "send-otp" && r.Method == http.MethodPost:
		body, _ := DecodeJSONMap(r, true)
		if err := validateProducerCaptcha(r, body); err != nil {
			WriteServiceError(w, err)
			return
		}
		phone, _ := body["phone"].(string)
		resp, err := c.svc.CollectSendOTP(ctx, phone)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
	case parts[0] == "verify-otp" && r.Method == http.MethodPost:
		body, _ := DecodeJSONMap(r, true)
		phone, _ := body["phone"].(string)
		otp, _ := body["otp"].(string)
		resp, err := c.svc.CollectVerifyOTP(ctx, phone, otp)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
	case parts[0] == "status" && len(parts) >= 2 && r.Method == http.MethodGet:
		resp, err := c.svc.CollectStatus(ctx, parts[1])
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
	case parts[0] == "kyc" && len(parts) >= 2 && r.Method == http.MethodPost:
		body, _ := DecodeJSONMap(r, true)
		if err := validateProducerCaptcha(r, body); err != nil {
			WriteServiceError(w, err)
			return
		}
		resp, err := c.svc.CollectKYC(ctx, parts[1], body)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, resp)
	default:
		WriteErrorJSON(w, http.StatusNotFound, "not found")
	}
}

func validateProducerCaptcha(r *http.Request, body map[string]interface{}) error {
	token, _ := body["recaptchaToken"].(string)
	return service.VerifyPublicFormCaptcha(r.Context(), token)
}
