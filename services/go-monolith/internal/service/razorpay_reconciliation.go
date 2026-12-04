package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/repository"
	"golang.org/x/sync/errgroup"
)

const razorpayBaseURL = "https://api.razorpay.com/v1"

func (s *CommerceDomainService) razorpayCredentials() (string, string) {
	key := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_ID"))
	secret := strings.TrimSpace(os.Getenv("RAZORPAY_KEY_SECRET"))
	if s.cfg != nil {
		if key == "" {
			key = strings.TrimSpace(s.cfg.RazorpayKeyID)
		}
		if secret == "" {
			secret = strings.TrimSpace(s.cfg.RazorpayKeySecret)
		}
	}
	return key, secret
}

func (s *CommerceDomainService) razorpayGet(ctx context.Context, path string, out any) error {
	key, secret := s.razorpayCredentials()
	if key == "" || secret == "" {
		return errors.New("Razorpay keys are missing")
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, razorpayBaseURL+path, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(key, secret)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Razorpay returned HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

func razorpayTime(entity map[string]interface{}, field string) time.Time {
	if unix := repository.Int64Val(entity, field); unix > 0 {
		return time.Unix(unix, 0).UTC()
	}
	return time.Time{}
}

func (s *CommerceDomainService) applySubscriptionWebhook(ctx context.Context, sub, payment map[string]interface{}, failed bool) error {
	paidCount := repository.Int64Val(sub, "paid_count")
	status := strings.ToLower(repository.StrVal(payment, "status"))
	if (!failed && (paidCount <= 0 || status != "captured")) || (failed && status != "failed") {
		return nil
	}
	if repository.Int64Val(payment, "amount_refunded") > 0 {
		return nil
	}
	charge := repositories.RazorpaySubscriptionCharge{
		SubscriptionID: repository.StrVal(sub, "id"), PaymentID: repository.StrVal(payment, "id"),
		OrderID: repository.StrVal(payment, "order_id"), AmountPaise: repository.Int64Val(payment, "amount"),
		Currency: repository.StrVal(payment, "currency"), Method: repository.StrVal(payment, "method"),
		PaidAt: razorpayTime(payment, "created_at"), PeriodEnd: razorpayTime(sub, "current_end"), Initial: paidCount == 1,
	}
	if failed {
		charge.Initial, charge.Failed = paidCount == 0, true
	}
	result, err := s.repo.ApplyRazorpaySubscriptionCharge(ctx, charge)
	if err == nil && result.Recorded && !failed {
		s.dispatchPaymentConfirmedAsync(ctx, result.UserID, result.PlanID, float64(charge.AmountPaise)/100, charge.Currency, charge.PaymentID, time.Now().UTC())
	}
	return err
}

func (s *CommerceDomainService) reconcileRazorpaySubscription(ctx context.Context, subID string) (int, error) {
	const pageSize = 100
	var paid []map[string]interface{}
	seen := make(map[string]bool)
	for skip := 0; ; skip += pageSize {
		query := url.Values{"subscription_id": {subID}, "count": {strconv.Itoa(pageSize)}, "skip": {strconv.Itoa(skip)}}
		var page struct{ Items []map[string]interface{} }
		if err := s.razorpayGet(ctx, "/invoices?"+query.Encode(), &page); err != nil {
			return 0, err
		}
		newInvoices := 0
		for _, invoice := range page.Items {
			id := repository.StrVal(invoice, "id")
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			newInvoices++
			partial, _ := invoice["partial_payment"].(bool)
			if repository.StrVal(invoice, "subscription_id") == subID && repository.StrVal(invoice, "status") == "paid" &&
				repository.StrVal(invoice, "payment_id") != "" && repository.Int64Val(invoice, "amount_paid") > 0 &&
				repository.Int64Val(invoice, "amount_due") == 0 && !partial {
				paid = append(paid, invoice)
			}
		}
		if len(page.Items) < pageSize {
			break
		}
		if newInvoices == 0 {
			return 0, errors.New("Razorpay repeated an invoice page")
		}
	}
	sort.SliceStable(paid, func(i, j int) bool {
		return razorpayTime(paid[i], "paid_at").Before(razorpayTime(paid[j], "paid_at"))
	})

	var processed int
	var failures []error
	for i, invoice := range paid {
		charge := repositories.RazorpaySubscriptionCharge{
			SubscriptionID: subID, PaymentID: repository.StrVal(invoice, "payment_id"),
			OrderID: repository.StrVal(invoice, "order_id"), AmountPaise: repository.Int64Val(invoice, "amount_paid"),
			Currency: repository.StrVal(invoice, "currency"), PaidAt: razorpayTime(invoice, "paid_at"),
			PeriodEnd: razorpayTime(invoice, "billing_end"), Initial: i == 0,
		}
		if charge.PeriodEnd.IsZero() && i == len(paid)-1 {
			// Older invoices can omit the billing dates. Match the payment to the current provider period.
			var sub map[string]interface{}
			if err := s.razorpayGet(ctx, "/subscriptions/"+url.PathEscape(subID), &sub); err != nil {
				failures = append(failures, err)
			} else if repository.StrVal(sub, "id") == subID && repository.Int64Val(sub, "paid_count") > 0 {
				start, end := razorpayTime(sub, "current_start"), razorpayTime(sub, "current_end")
				if !start.IsZero() && !charge.PaidAt.Before(start) && charge.PaidAt.Before(end) {
					charge.PeriodEnd = end
				}
			}
		}
		if charge.PeriodEnd.After(time.Now()) {
			// A paid invoice can still exist after an external refund. Check the payment before extending access.
			var payment map[string]interface{}
			if err := s.razorpayGet(ctx, "/payments/"+url.PathEscape(charge.PaymentID), &payment); err != nil {
				failures = append(failures, err)
				continue
			}
			if repository.StrVal(payment, "status") == "refunded" || repository.Int64Val(payment, "amount_refunded") > 0 {
				continue
			}
			if repository.StrVal(payment, "id") != charge.PaymentID || repository.StrVal(payment, "status") != "captured" ||
				repository.Int64Val(payment, "amount") != charge.AmountPaise || !strings.EqualFold(repository.StrVal(payment, "currency"), charge.Currency) {
				failures = append(failures, fmt.Errorf("payment %s could not be confirmed against the paid invoice", charge.PaymentID))
				continue
			}
			charge.Method = repository.StrVal(payment, "method")
		}
		if result, err := s.repo.ApplyRazorpaySubscriptionCharge(ctx, charge); err != nil {
			failures = append(failures, fmt.Errorf("payment %s: %w", charge.PaymentID, err))
		} else if result.Recorded {
			processed++
		}
	}
	return processed, errors.Join(failures...)
}

// ReconcileRazorpaySubscriptionBatch walks local mandates using a cursor so a busy billing cycle eventually checks every batch.
func (s *CommerceDomainService) ReconcileRazorpaySubscriptionBatch(ctx context.Context, afterID int64) (int64, bool, error) {
	key, secret := s.razorpayCredentials()
	if key == "" || secret == "" {
		return 0, false, nil
	}
	_, next, more, err := s.reconcileRazorpaySubscriptions(ctx, afterID, "")
	return next, more, err
}

func (s *CommerceDomainService) reconcileRazorpaySubscriptions(ctx context.Context, afterID int64, subscriptionID string) (map[string]int, int64, bool, error) {
	const batchSize = 20
	stats := map[string]int{"subscriptions": 0, "payments": 0}
	targets, err := s.repo.ListRazorpaySubscriptionTargets(ctx, afterID, subscriptionID, batchSize)
	if err != nil {
		return stats, afterID, false, err
	}
	if len(targets) == 0 && subscriptionID != "" {
		return stats, 0, false, NotFoundErr("Razorpay subscription is missing from local checkout records")
	}
	var wg sync.Mutex
	var failures []error
	var group errgroup.Group
	group.SetLimit(4)
	for _, target := range targets {
		group.Go(func() error {
			count, err := s.reconcileRazorpaySubscription(ctx, target.SubscriptionID)
			wg.Lock()
			defer wg.Unlock()
			stats["payments"] += count
			if err != nil {
				failures = append(failures, fmt.Errorf("subscription %s: %w", target.SubscriptionID, err))
			} else {
				stats["subscriptions"]++
			}
			return nil
		})
	}
	_ = group.Wait()
	if ctx.Err() != nil {
		return stats, afterID, false, ctx.Err()
	}
	if len(targets) == batchSize {
		return stats, targets[len(targets)-1].ID, true, errors.Join(failures...)
	}
	return stats, 0, false, errors.Join(failures...)
}

// SyncRazorpay uses provider reads to recover payments when webhook delivery is delayed.
func (s *CommerceDomainService) SyncRazorpay(ctx context.Context, subscriptionID string) (map[string]interface{}, error) {
	key, secret := s.razorpayCredentials()
	if key == "" || secret == "" {
		return nil, BadRequestErr("Razorpay keys are missing")
	}
	if subscriptionID != "" && !strings.HasPrefix(subscriptionID, "sub_") {
		return nil, BadRequestErr("Enter a Razorpay subscription ID")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var subErr, payErr error
	var stats map[string]int
	var more bool
	var directCount int
	var group errgroup.Group
	group.Go(func() error {
		stats, _, more, subErr = s.reconcileRazorpaySubscriptions(ctx, 0, subscriptionID)
		return nil
	})
	if subscriptionID == "" {
		group.Go(func() error {
			directCount, payErr = s.syncRecentDirectPayments(ctx)
			return nil
		})
	}
	_ = group.Wait()
	if subscriptionID != "" && subErr != nil {
		return nil, subErr
	}
	stats["payments"] += directCount
	status := "ok"
	if subErr != nil || payErr != nil {
		log.Printf("[razorpay-sync] subscriptions=%v payments=%v", subErr, payErr)
		status = "partial"
	}
	return map[string]interface{}{"status": status, "synced": stats, "moreSubscriptions": more}, nil
}

func (s *CommerceDomainService) syncRecentDirectPayments(ctx context.Context) (int, error) {
	var page struct{ Items []map[string]interface{} }
	if err := s.razorpayGet(ctx, "/payments?count=100", &page); err != nil {
		return 0, err
	}
	var count int
	var failures []error
	for _, payment := range page.Items {
		status := strings.ToUpper(repository.StrVal(payment, "status"))
		if (status != "CAPTURED" && status != "FAILED") || repository.Int64Val(payment, "amount_refunded") > 0 {
			continue
		}
		isNew, uid, pid, amt, currency, id, err := s.repo.UpsertRazorpayPayment(ctx, payment, nil, status, time.Now().UTC())
		if err != nil {
			failures = append(failures, err)
		} else if isNew {
			count++
			s.dispatchPaymentConfirmedAsync(ctx, uid, pid, amt, currency, id, time.Now().UTC())
		}
	}
	return count, errors.Join(failures...)
}
