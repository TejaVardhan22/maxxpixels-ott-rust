package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// ServiceError carries an HTTP-mapped status code and user-facing message from the service layer.
type ServiceError struct {
	Status  int
	Message string
	Payload map[string]interface{}
	Cause   error
}

func (e *ServiceError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *ServiceError) Unwrap() error { return e.Cause }

// NewServiceErrorWithCause keeps the technical cause separate from the user-facing message.
func NewServiceErrorWithCause(status int, message string, cause error) *ServiceError {
	return &ServiceError{Status: status, Message: message, Cause: cause}
}

// NewServiceError builds a ServiceError.
func NewServiceError(status int, message string) *ServiceError {
	return &ServiceError{Status: status, Message: message}
}

// NewServiceJSONError builds a ServiceError with a structured JSON error payload.
func NewServiceJSONError(status int, payload map[string]interface{}) *ServiceError {
	msg := ""
	if m, ok := payload["message"].(string); ok {
		msg = m
	} else if e, ok := payload["error"].(string); ok {
		msg = e
	}
	return &ServiceError{Status: status, Message: msg, Payload: payload}
}

// ExtractServiceError unpacks a *ServiceError if present, defaulting to 500.
func ExtractServiceError(err error) (int, string, map[string]interface{}) {
	if err == nil {
		return 500, "", nil
	}
	var se *ServiceError
	if errors.As(err, &se) && se != nil {
		return se.Status, se.Message, se.Payload
	}
	return 500, err.Error(), nil
}

// StorageUploader abstracts file/avatar uploads to Bunny/local storage (DIP).
type StorageUploader interface {
	UploadBytes(folder, filename string, data []byte, contentType string) (string, error)
}

// VerifyRazorpaySignature validates Razorpay HMAC-SHA256 payment/subscription signatures.
func VerifyRazorpaySignature(orderID, paymentID, subscriptionID, signature, secret string) bool {
	if secret == "" || signature == "" || paymentID == "" {
		return false
	}
	payload := ""
	if subscriptionID != "" {
		payload = paymentID + "|" + subscriptionID
	} else if orderID != "" {
		payload = orderID + "|" + paymentID
	} else {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(strings.ToLower(signature)), []byte(strings.ToLower(expected)))
}

// FormatDurationReadable formats seconds helper if needed.
func FormatRupeeAmount(amount float64, currency string) string {
	return fmt.Sprintf("₹%.2f %s", amount, currency)
}

// NotFoundErr returns a standard 404 ServiceError.
func NotFoundErr(msg string) error {
	return NewServiceError(404, msg)
}

// BadRequestErr returns a standard 400 ServiceError.
func BadRequestErr(msg string) error {
	return NewServiceError(400, msg)
}

// UnauthorizedErr returns a standard 401 ServiceError.
func UnauthorizedErr(msg string) error {
	return NewServiceError(401, msg)
}

// ForbiddenErr returns a standard 403 ServiceError.
func ForbiddenErr(msg string) error {
	return NewServiceError(403, msg)
}

// ConflictErr returns a standard 409 ServiceError.
func ConflictErr(msg string) error {
	return NewServiceError(409, msg)
}

// Ensure unused context import check isn't needed elsewhere.
var _ = context.Background
