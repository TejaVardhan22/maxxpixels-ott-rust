package repository

import "testing"

func TestRuntimeDDLAllowed(t *testing.T) {
	t.Setenv("GO_ENV", "production")
	if runtimeDDLAllowed() {
		t.Fatal("production must not run startup DDL")
	}
	t.Setenv("GO_ENV", "development")
	if !runtimeDDLAllowed() {
		t.Fatal("development schema setup must remain available")
	}
}

func TestNotificationTemplateProductionMapping(t *testing.T) {
	cols := map[string]bool{"code": true, "name": true, "channel": true, "title_template": true, "body_template": true}
	row := notificationTemplateFields(cols, map[string]interface{}{"code": "WELCOME", "name": "Welcome", "title": "Hello", "body": "Welcome!", "channel": "EMAIL", "days_before_expiry": 3})
	if row["title_template"] != "Hello" || row["body_template"] != "Welcome!" || row["code"] != "WELCOME" || row["title"] != nil || row["days_before_expiry"] != nil {
		t.Fatalf("incorrect production columns: %v", row)
	}
	result := normalizeNotificationTemplate(row)
	if result["title"] != "Hello" || result["body"] != "Welcome!" {
		t.Fatalf("incorrect API aliases: %v", result)
	}
	legacy := notificationTemplateFields(map[string]bool{"title": true, "body": true}, map[string]interface{}{"title": "Hello", "body": "Welcome!"})
	if legacy["title"] != "Hello" || legacy["body"] != "Welcome!" || legacy["title_template"] != nil {
		t.Fatalf("legacy schema changed: %v", legacy)
	}
}
