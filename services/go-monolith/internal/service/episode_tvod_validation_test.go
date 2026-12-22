package service

import "testing"

func TestEpisodeRentalValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		body  map[string]interface{}
		valid bool
	}{
		{"series only", map[string]interface{}{"rent_price": 0}, true},
		{"episode rental", map[string]interface{}{"rent_price": 10, "validity_hours": 48}, true},
		{"missing duration", map[string]interface{}{"rent_price": 10}, false},
		{"negative price", map[string]interface{}{"rent_price": -1}, false},
		{"sub rupee", map[string]interface{}{"rent_price": 0.5, "validity_hours": 24}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if (validateEpisodeRental(tc.body) == nil) != tc.valid {
				t.Fatalf("unexpected validation result for %v", tc.body)
			}
		})
	}
}
