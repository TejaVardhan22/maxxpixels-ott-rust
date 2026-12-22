package targeting

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"adsserver-go/internal/repository"
)

type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type PageContext struct {
	URL      string   `json:"url"`
	Domain   string   `json:"domain"`
	Category string   `json:"category"`
	Keywords []string `json:"keywords"`
}

type DeviceContext struct {
	Type     string `json:"type"`
	OS       string `json:"os"`
	Browser  string `json:"browser"`
	Language string `json:"language"`
}

type AppContext struct {
	BundleID string `json:"bundle_id"`
	Version  string `json:"version"`
}

type UserContext struct {
	ID       string   `json:"id"`
	Segments []string `json:"segments"`
}

type ContextGeo struct {
	Country string `json:"country"`
	Region  string `json:"region"`
}

type AdRequest struct {
	PublisherID string        `json:"publisher_id"`
	PropertyID  string        `json:"property_id"`
	PlacementID string        `json:"placement_id"`
	Formats     []string      `json:"formats"`
	Sizes       []Size        `json:"sizes"`
	Page        PageContext   `json:"page"`
	Device      DeviceContext `json:"device"`
	App         AppContext    `json:"app"`
	User        UserContext   `json:"user"`
	Context     ContextGeo    `json:"context"`
	Consent     *Consent      `json:"consent,omitempty"`
}

type Consent struct {
	Personalization bool `json:"personalization"`
	Analytics       bool `json:"analytics"`
	Advertising     bool `json:"advertising"`
}

// Evaluate evaluates a set of targeting rules against an AdRequest.
func Evaluate(rules []repository.TargetingRule, req *AdRequest) bool {
	for _, rule := range rules {
		if !evaluateRule(rule, req) {
			return false
		}
	}
	return true
}

func evaluateRule(rule repository.TargetingRule, req *AdRequest) bool {
	operator := strings.ToUpper(rule.Operator)
	var matched bool

	switch strings.ToUpper(rule.RuleType) {
	case "GEO_COUNTRY":
		matched = slices.Contains(rule.Values, req.Context.Country)

	case "DEVICE_TYPE":
		matched = slices.Contains(rule.Values, req.Device.Type)

	case "DEVICE_OS":
		matched = slices.Contains(rule.Values, req.Device.OS)

	case "BROWSER":
		matched = slices.Contains(rule.Values, req.Device.Browser)

	case "CATEGORIES":
		matched = slices.Contains(rule.Values, req.Page.Category)

	case "KEYWORDS":
		// Match if any request keyword overlaps with rule values
		for _, kw := range req.Page.Keywords {
			if slices.Contains(rule.Values, kw) {
				matched = true
				break
			}
		}

	case "AUDIENCE":
		// Respect privacy consent: if personalization is disabled, we must skip audience checks (contextual only)
		if req.Consent != nil && !req.Consent.Personalization {
			matched = false
		} else {
			for _, seg := range req.User.Segments {
				if slices.Contains(rule.Values, seg) {
					matched = true
					break
				}
			}
		}

	case "DAYPART":
		// Expect values in format "DayOfWeek:HourStart-HourEnd" e.g., "Monday:9-17"
		now := time.Now()
		weekday := now.Weekday().String()
		hour := now.Hour()
		for _, val := range rule.Values {
			parts := strings.Split(val, ":")
			if len(parts) == 2 && strings.EqualFold(parts[0], weekday) {
				hours := strings.Split(parts[1], "-")
				if len(hours) == 2 {
					start, _ := strconv.Atoi(hours[0])
					end, _ := strconv.Atoi(hours[1])
					if hour >= start && hour <= end {
						matched = true
						break
					}
				}
			}
		}

	default:
		matched = true // Unknown rules default to pass
	}

	if operator == "EXCLUDE" {
		return !matched
	}
	// Default to INCLUDE behavior
	return matched
}
