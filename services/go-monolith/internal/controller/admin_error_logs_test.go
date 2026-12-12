package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
	"github.com/maxxpixels/go-monolith/internal/service"
)

type errorLogsRepo struct {
	repositories.AdminOpsRepository
	summary bool
	id      int64
	calls   int
}

func (*errorLogsRepo) EnsureNotificationTables() {}
func (*errorLogsRepo) EnsureBackupTable()        {}
func (*errorLogsRepo) EnsureSecurityTables()     {}
func (*errorLogsRepo) EnsureOpsChatTable()       {}
func (*errorLogsRepo) EnsureAppErrorLogsTable()  {}

func (r *errorLogsRepo) ListAppErrorLogs(_ context.Context, _ int, _, _, _ string, summary bool, id int64) ([]map[string]interface{}, error) {
	r.summary, r.id = summary, id
	r.calls++
	return []map[string]interface{}{}, nil
}

func TestAdminErrorLogSummaryAndDetail(t *testing.T) {
	repo := &errorLogsRepo{}
	controller := NewAdminOpsController(service.NewAdminOpsDomainService(repo, nil, nil, nil, nil, nil, nil), "")
	for _, tc := range []struct {
		query      string
		wantStatus int
		summary    bool
		id         int64
	}{
		{"?view=summary", http.StatusOK, true, 0},
		{"?id=42", http.StatusOK, false, 42},
		{"", http.StatusOK, false, 0},
		{"?id=-1", http.StatusBadRequest, false, 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			before := repo.calls
			res := httptest.NewRecorder()
			controller.AdminAppErrorLogs(res, httptest.NewRequest(http.MethodGet, "/api/v1/admin/error-logs"+tc.query, nil))
			if res.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", res.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusOK {
				if repo.calls != before+1 || repo.summary != tc.summary || repo.id != tc.id {
					t.Fatalf("unexpected query: summary %v, id %d, calls %d", repo.summary, repo.id, repo.calls-before)
				}
			} else if repo.calls != before {
				t.Fatal("invalid ID reached the repository")
			}
		})
	}
}
