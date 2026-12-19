package service

import (
	"context"
	"net/http"
	"reflect"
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

func TestCampaignNotificationInsertProductionAndLegacy(t *testing.T) {
	camp := QueuedPushCampaign{Title: "Title", Body: "Message", Category: "promotion"}
	for _, tc := range []struct {
		name     string
		optional []string
		query    string
		args     []interface{}
	}{
		{"production", nil, "INSERT INTO notifications(title,message,channel,action_url) VALUES (?,?,?,?) RETURNING id", []interface{}{"Title", "Message", "PUSH", "/notifications"}},
		{"legacy", []string{"body", "type", "ignored"}, "INSERT INTO notifications(title,message,channel,action_url,body,type) VALUES (?,?,?,?,?,?) RETURNING id", []interface{}{"Title", "Message", "PUSH", "/notifications", "Message", "promotion"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query, args := campaignNotificationInsert(camp, tc.optional)
			if query != tc.query || !reflect.DeepEqual(args, tc.args) {
				t.Fatalf("unexpected insert: %s %v", query, args)
			}
		})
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
