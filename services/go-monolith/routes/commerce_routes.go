package routes

import (
	"net/http"

	"github.com/maxxpixels/go-monolith/internal/wire"
)

func registerCommerceRoutes(r *http.ServeMux, c *wire.Container) {
	cc := c.CommerceController
	svh := c.SubscriptionV2Handler
	tvh := c.TVODHandler
	cph := c.ContentPurchaseHandler

	// Subscriptions (v2 + public)
	r.HandleFunc("/api/v1/subscriptions/create", svh.Create)
	r.HandleFunc("/api/subscriptions/create", svh.Create)
	r.HandleFunc("/subscriptions/create", svh.Create)
	r.HandleFunc("/api/v1/subscriptions/active", svh.GetActive)
	r.HandleFunc("/api/subscriptions/active", svh.GetActive)
	r.HandleFunc("/subscriptions/active", svh.GetActive)
	r.HandleFunc("/api/v1/subscriptions/cancel", svh.Cancel)
	r.HandleFunc("/api/subscriptions/cancel", svh.Cancel)
	r.HandleFunc("/subscriptions/cancel", svh.Cancel)
	r.HandleFunc("/api/v1/subscriptions", cc.PublicSubscriptionList)
	r.HandleFunc("/api/subscriptions", cc.PublicSubscriptionList)
	r.HandleFunc("/api/v1/subscription-plans", cc.PublicSubscriptionPlans)
	r.HandleFunc("/api/subscription-plans", cc.PublicSubscriptionPlans)
	r.HandleFunc("/api/v1/plans", cc.PublicSubscriptionPlans)
	r.HandleFunc("/api/plans", cc.PublicSubscriptionPlans)
	r.HandleFunc("/plans", cc.PublicSubscriptionPlans)

	// Payments & Razorpay Webhooks
	r.HandleFunc("/api/v1/payments/order", cc.PaymentCreateOrder)
	r.HandleFunc("/api/v1/payments/create-order", cc.PaymentCreateOrder)
	r.HandleFunc("/api/v1/payments/orders", cc.PaymentCreateOrder)
	r.HandleFunc("/api/v1/payments/initiate", cc.PaymentCreateOrder)
	r.HandleFunc("/api/v1/payments/verify", cc.PaymentVerify)
	r.HandleFunc("/api/v1/payments/verify-payment", cc.PaymentVerify)
	r.HandleFunc("/api/v1/payments/confirm", cc.PaymentVerify)

	r.HandleFunc("/api/v1/subscription/status", cc.PublicSubscriptionStatus)
	r.HandleFunc("/api/subscription/status", cc.PublicSubscriptionStatus)
	r.HandleFunc("/subscription/status", cc.PublicSubscriptionStatus)
	r.HandleFunc("/api/v1/subscriptions/status", cc.PublicSubscriptionStatus)
	r.HandleFunc("/api/v1/subscriptions/my", cc.PublicSubscriptionStatus)
	r.HandleFunc("/api/v1/payments/my-transactions", cc.PublicPaymentList)
	r.HandleFunc("/api/v1/payments/history", cc.PublicPaymentList)
	r.HandleFunc("/api/v1/payments/my-subscription", cc.PublicSubscriptionStatus)
	r.HandleFunc("/api/v1/payments/subscription", cc.PublicSubscriptionStatus)

	r.HandleFunc("/api/v1/payments/webhook/razorpay", cc.RazorpayWebhook)
	r.HandleFunc("/api/v1/payments/webhooks/razorpay", cc.RazorpayWebhook)
	r.HandleFunc("/api/payments/webhook/razorpay", cc.RazorpayWebhook)
	r.HandleFunc("/api/payments/webhooks/razorpay", cc.RazorpayWebhook)
	r.HandleFunc("/api/v1/payments", cc.PublicPaymentList)
	r.HandleFunc("/api/v1/tvod/products", cc.TvodProducts)
	r.HandleFunc("/api/v1/tvod/purchases", cc.TvodPurchases)
	r.HandleFunc("/api/v1/tvod/purchase", cc.TvodPurchase)
	r.HandleFunc("/api/payments/order", cc.PaymentCreateOrder)
	r.HandleFunc("/api/payments/create-order", cc.PaymentCreateOrder)
	r.HandleFunc("/api/payments/verify", cc.PaymentVerify)
	r.HandleFunc("/api/payments/my-transactions", cc.PublicPaymentList)
	r.HandleFunc("/api/payments", cc.PublicPaymentList)
	r.HandleFunc("/api/tvod/products", cc.TvodProducts)
	r.HandleFunc("/api/tvod/purchases", cc.TvodPurchases)
	r.HandleFunc("/api/tvod/purchase", cc.TvodPurchase)

	// Coupon validation
	for _, p := range []string{"/api/v1/coupons/validate", "/api/coupons/validate", "/api/v1/plans/validate-coupon", "/api/plans/validate-coupon"} {
		r.HandleFunc(p, cc.CouponValidate)
	}

	// TVOD v2 & Content Purchases
	r.HandleFunc("/api/v1/tvod/v2/products", tvh.List)
	r.HandleFunc("/api/tvod/v2/products", tvh.List)
	r.HandleFunc("/tvod/v2/products", tvh.List)
	r.HandleFunc("/api/v1/tvod/v2/by-content", tvh.GetByContent)
	r.HandleFunc("/api/tvod/v2/by-content", tvh.GetByContent)
	r.HandleFunc("/tvod/v2/by-content", tvh.GetByContent)

	r.HandleFunc("/api/v1/content-purchases", cph.Create)
	r.HandleFunc("/api/content-purchases", cph.Create)
	r.HandleFunc("/content-purchases", cph.Create)
	r.HandleFunc("/api/v1/content-purchases/user", cph.ListByUser)
	r.HandleFunc("/api/content-purchases/user", cph.ListByUser)
	r.HandleFunc("/content-purchases/user", cph.ListByUser)

	// Admin Commerce (Plans, Payments Analytics, Payments, Coupons, Razorpay Sync)
	for _, pfx := range []string{"/admin/plans", "/api/admin/plans", "/api/v1/admin/plans"} {
		r.HandleFunc(pfx, cc.AdminPlans)
		r.HandleFunc(pfx+"/", cc.AdminPlans)
	}
	for _, pfx := range []string{"/admin/payments/analytics", "/api/admin/payments/analytics", "/api/v1/admin/payments/analytics"} {
		r.HandleFunc(pfx, cc.AdminPaymentsAnalytics)
	}
	for _, pfx := range []string{"/admin/payments", "/api/admin/payments", "/api/v1/admin/payments"} {
		r.HandleFunc(pfx, cc.AdminPayments)
		r.HandleFunc(pfx+"/", cc.AdminPayments)
	}
	for _, pfx := range []string{"/admin/razorpay/sync", "/api/admin/razorpay/sync", "/api/v1/admin/razorpay/sync"} {
		r.HandleFunc(pfx, cc.RazorpaySync)
	}
	for _, pfx := range []string{"/admin/coupons", "/api/admin/coupons", "/api/v1/admin/coupons"} {
		r.HandleFunc(pfx, cc.AdminCoupons)
		r.HandleFunc(pfx+"/", cc.AdminCoupons)
	}
}
