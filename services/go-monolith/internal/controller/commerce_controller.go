package controller

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/maxxpixels/go-monolith/internal/repository"
	"github.com/maxxpixels/go-monolith/internal/service"
)

// CommerceController handles plans, subscriptions, payment orders, TVOD, coupons, refunds, and Razorpay webhooks/sync.
type CommerceController struct {
	svc       *service.CommerceDomainService
	jwtSecret string
}

// NewCommerceController creates a CommerceController.
func NewCommerceController(svc *service.CommerceDomainService, jwtSecret string) *CommerceController {
	return &CommerceController{svc: svc, jwtSecret: jwtSecret}
}

func (c *CommerceController) PublicSubscriptionStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	uid := ExtractUserID(r, c.jwtSecret)
	if uid <= 0 && (r.Header.Get("Authorization") != "" || r.Header.Get("User-Token") != "") {
		WriteServiceError(w, service.UnauthorizedErr("Sign in to check your subscription."))
		return
	}
	resp, err := c.svc.GetPublicSubscriptionStatus(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) PublicSubscriptionPlans(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.ListPublicSubscriptionPlans(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) PublicSubscriptionList(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.ListPublicSubscriptions(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) PublicPaymentList(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.ListPublicPayments(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) TvodProducts(w http.ResponseWriter, r *http.Request) {
	resp, err := c.svc.ListTVODProducts(r.Context())
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) TvodPurchases(w http.ResponseWriter, r *http.Request) {
	uid := ExtractUserID(r, c.jwtSecret)
	resp, err := c.svc.ListTVODPurchases(r.Context(), uid)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) TVODRentalStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	contentID, _ := strconv.ParseInt(r.PathValue("contentID"), 10, 64)
	uid := ExtractUserID(r, c.jwtSecret)
	var status map[string]interface{}
	var err error
	if raw := r.URL.Query().Get("episodeId"); raw != "" {
		episodeID, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || episodeID <= 0 {
			http.Error(w, "invalid episode ID", http.StatusBadRequest)
			return
		}
		status, err = c.svc.EpisodeRentalStatus(r.Context(), uid, contentID, episodeID)
	} else {
		status, err = c.svc.TVODRentalStatus(r.Context(), uid, contentID)
	}
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, status)
}

func (c *CommerceController) TvodPurchase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	resp, err := c.svc.PurchaseTVOD(r.Context(), uid, body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) CouponValidate(w http.ResponseWriter, r *http.Request) {
	var body map[string]interface{}
	if r.Method == http.MethodPost {
		body, _ = DecodeJSONMap(r, true)
	}
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" && body != nil {
		if v, ok := body["code"].(string); ok {
			code = v
		} else if v, ok := body["unique_id"].(string); ok {
			code = v
		}
	}
	amount := repository.ToFloat64Any(r.URL.Query().Get("amount"))
	if amount == 0 && body != nil {
		amount = repository.ToFloat64Any(body["amount"])
	}
	planID := repository.ToInt64(r.URL.Query().Get("planId"))
	if planID == 0 {
		planID = repository.ToInt64(r.URL.Query().Get("plan_id"))
	}
	if planID == 0 && body != nil {
		planID = repository.ToInt64(repository.FirstNonNil(body["planId"], body["plan_id"], body["packageId"], body["package_id"]))
	}
	resp, err := c.svc.ValidateCouponWithPlan(r.Context(), code, amount, planID)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) PaymentCreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	resp, err := c.svc.CreatePaymentOrder(r.Context(), uid, body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) PaymentVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	uid := ExtractUserID(r, c.jwtSecret)
	body, _ := DecodeJSONMap(r, true)
	resp, err := c.svc.VerifyPayment(r.Context(), uid, body)
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) RazorpayWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	resp, svcErr := c.svc.ProcessRazorpayWebhook(r.Context(), body, r.Header.Get("X-Razorpay-Signature"))
	if svcErr != nil {
		WriteServiceError(w, svcErr)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) RazorpaySync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	resp, err := c.svc.SyncRazorpay(r.Context(), strings.TrimSpace(r.URL.Query().Get("subscriptionId")))
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	WriteJSON(w, resp)
}

func (c *CommerceController) AdminPlans(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/plans", "api/admin/plans", "admin/plans")
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.AdminListPlans(ctx)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.AdminCreatePlan(ctx, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if len(parts) == 2 && parts[1] == "toggle-status" {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		next, svcErr := c.svc.AdminTogglePlanStatus(ctx, id)
		if svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "isActive": next, "active": next})
		return
	}
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if svcErr := c.svc.AdminUpdatePlan(ctx, id, body); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
	case http.MethodDelete:
		if svcErr := c.svc.AdminDeletePlan(ctx, id); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (c *CommerceController) AdminPaymentsAnalytics(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, c.svc.AdminGetPaymentAnalytics(r.Context()))
}

func (c *CommerceController) AdminPayments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/payments", "api/admin/payments", "admin/payments")
	if len(parts) == 0 {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rows, err := c.svc.AdminListPayments(ctx, strings.TrimSpace(r.URL.Query().Get("search")), strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("billingType"))))
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, rows)
		return
	}
	if parts[0] == "tvod" && (len(parts) == 1 || (len(parts) == 2 && parts[1] == "export")) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		export := len(parts) == 2
		filter, err := tvodPurchaseFilter(r, export)
		if err != nil {
			WriteErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		if export {
			c.downloadTVODPurchases(w, r, filter)
			return
		}
		page := 1
		if raw := r.URL.Query().Get("page"); raw != "" {
			value, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || value < 1 || value > 1000000 {
				WriteErrorJSON(w, http.StatusBadRequest, "Invalid page number")
				return
			}
			page = int(value)
		}
		result, err := c.svc.AdminListTVODPurchases(ctx, filter, page)
		if err != nil {
			WriteServiceError(w, err)
			return
		}
		WriteJSON(w, result)
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if len(parts) == 3 && parts[1] == "refund" {
		action := parts[2]
		if r.Method == http.MethodPost && action == "request-otp" {
			result, svcErr := c.svc.RequestRefundOTP(ctx, ExtractUserID(r, c.jwtSecret), id)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, result)
			return
		}
		if r.Method == http.MethodPost && action == "confirm" {
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				WriteErrorJSON(w, http.StatusBadRequest, "invalid json")
				return
			}
			otp := fmt.Sprintf("%v", body["otp"])
			if otp == "<nil>" {
				otp = ""
			}
			reason, _ := body["reason"].(string)
			if svcErr := c.svc.ConfirmRefund(ctx, ExtractUserID(r, c.jwtSecret), id, otp, reason); svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteJSON(w, map[string]interface{}{"id": id, "status": "REFUNDED", "message": "Refund processed successfully"})
			return
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (c *CommerceController) AdminCoupons(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, parts := StripPrefixes(r.URL.Path, "api/v1/admin/coupons", "api/admin/coupons", "admin/coupons")
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodGet:
			rows, err := c.svc.AdminListCoupons(ctx)
			if err != nil {
				WriteServiceError(w, err)
				return
			}
			WriteJSON(w, rows)
		case http.MethodPost:
			body, err := DecodeJSONMap(r, false)
			if err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			created, svcErr := c.svc.AdminCreateCoupon(ctx, body)
			if svcErr != nil {
				WriteServiceError(w, svcErr)
				return
			}
			WriteStatusJSON(w, http.StatusCreated, created)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		body, err := DecodeJSONMap(r, false)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if svcErr := c.svc.AdminUpdateCoupon(ctx, id, body); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "updated"})
	case http.MethodDelete:
		if svcErr := c.svc.AdminDeleteCoupon(ctx, id); svcErr != nil {
			WriteServiceError(w, svcErr)
			return
		}
		WriteJSON(w, map[string]interface{}{"id": id, "status": "deleted"})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
