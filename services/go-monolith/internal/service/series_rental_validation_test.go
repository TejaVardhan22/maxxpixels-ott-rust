package service

import "testing"

func TestSeriesRentalValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		body map[string]interface{}
		ok   bool
	}{
		{"missing duration", map[string]interface{}{"monetization": "TVOD", "rent_price": 20}, false},
		{"configured", map[string]interface{}{"monetization": "TVOD", "rent_price": 20, "validity_hours": 48}, true},
		{"fractional hours", map[string]interface{}{"access_type": "TVOD", "rent_price": 20, "validity_hours": 1.5}, false},
		{"episode only", map[string]interface{}{"monetization": "TVOD", "rent_price": 0}, true},
		{"negative price", map[string]interface{}{"monetization": "TVOD", "rent_price": -1}, false},
		{"invalid price", map[string]interface{}{"monetization": "TVOD", "rent_price": "invalid"}, false},
		{"missing price", map[string]interface{}{"monetization": "TVOD"}, false},
		{"subscription", map[string]interface{}{"monetization": "SVOD"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateSeriesRental(tc.body); (err == nil) != tc.ok {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
