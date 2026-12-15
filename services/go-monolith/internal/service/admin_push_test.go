package service

import (
	"context"
	"net/http"
	"testing"
)

func TestNormalizePushTopic(t *testing.T) {
	for input, want := range map[string]string{
		"": "all_users", " all ": "all_users", "all_users": "all_users", "new_releases": "new_releases",
	} {
		if got := normalizePushTopic(input); got != want {
			t.Errorf("normalizePushTopic(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestAdminPushRejectsSendingWhenDisabled(t *testing.T) {
	svc := &AdminOpsDomainService{}
	_, userErr := svc.PushUserNotification(context.Background(), 304, "Title", "Body", "")
	topicErr := svc.PushTopicNotification("all", "Title", "Body", "")
	for _, err := range []error{userErr, topicErr} {
		if status, _, _ := ExtractServiceError(err); status != http.StatusConflict {
			t.Fatalf("expected disabled push to fail before queueing, got %v", err)
		}
	}
}
