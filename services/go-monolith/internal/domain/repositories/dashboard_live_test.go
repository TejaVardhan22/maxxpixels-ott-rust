package repositories

import (
	"encoding/json"
	"testing"
)

func TestDashboardLiveTopViewsOnlyIncludeLiveFields(t *testing.T) {
	snapshot := DashboardLiveMetrics{
		TopViews: []DashboardTopView{{ID: 1, Title: "Example", ContentType: "MOVIE", TotalViews: 101}},
	}
	payload, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		TopViews []map[string]json.RawMessage
	}
	if err := json.Unmarshal(payload, &response); err != nil {
		t.Fatal(err)
	}
	if len(response.TopViews) != 1 || string(response.TopViews[0]["totalViews"]) != "101" {
		t.Fatalf("unexpected live view count: %s", payload)
	}
	for _, field := range []string{"watchHours", "totalRevenue"} {
		if _, exists := response.TopViews[0][field]; exists {
			t.Fatalf("%s belongs to the overview and must not be sent as a live zero", field)
		}
	}
}
