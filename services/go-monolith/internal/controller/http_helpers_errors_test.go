package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/service"
	"github.com/maxxpixels/go-monolith/pkg/httpx"
)

func TestServiceErrorResponseAndMonitoring(t *testing.T) {
	var captured httpx.ServerErrorRecord
	httpx.SetServerErrorRecorder(func(rec httpx.ServerErrorRecord) { captured = rec })
	t.Cleanup(func() { httpx.SetServerErrorRecorder(nil) })
	cause := errors.New("database password=private-test-value")
	err := service.NewServiceErrorWithCause(502, "Unable to check payment status", cause)
	if !errors.Is(err, cause) {
		t.Fatal("original cause lost")
	}
	handler := httpx.MonitoringMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { WriteServiceError(w, err) }))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/payment", nil))
	var body map[string]interface{}
	if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil {
		t.Fatal(e)
	}
	if w.Code != 502 || body["message"] != "Unable to check payment status" || body["code"] != "PAYMENT_UNAVAILABLE" || body["success"] != false {
		t.Fatalf("unexpected response: %d %v", w.Code, body)
	}
	if body["referenceId"] != captured.ReferenceID || w.Header().Get("X-Error-Reference") != captured.ReferenceID || captured.ReferenceID == "" {
		t.Fatal("correlation missing")
	}
	if strings.Contains(w.Body.String(), "private-test-value") || !strings.Contains(captured.RawError, "private-test-value") {
		t.Fatal("cause was exposed or lost")
	}
}

func TestErrorEnvelopePreservesBusinessFieldsAndMasksInternalPayload(t *testing.T) {
	w := httptest.NewRecorder()
	WriteServiceError(w, service.NewServiceJSONError(403, map[string]interface{}{"code": "TVOD_RENTAL_REQUIRED", "message": "Rent this title to continue watching.", "contentId": 123}))
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["code"] != "TVOD_RENTAL_REQUIRED" || body["contentId"] != float64(123) || body["status"] != float64(403) {
		t.Fatalf("business response changed: %v", body)
	}
	w = httptest.NewRecorder()
	WriteServiceError(w, service.NewServiceJSONError(500, map[string]interface{}{"message": "internal private-test-value", "extra": "private-test-value"}))
	if strings.Contains(w.Body.String(), "private-test-value") {
		t.Fatal("internal payload leaked")
	}
	w = httptest.NewRecorder()
	WriteServiceError(w, nil)
	if w.Code != 500 {
		t.Fatalf("nil error should produce safe 500, got %d", w.Code)
	}
}
