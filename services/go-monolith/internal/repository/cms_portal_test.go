package repository

import "testing"

func TestSectionPortal(t *testing.T) {
	for slug, want := range map[string]string{
		"cms-kannada-trending-123":                   PortalKannada,
		"cms-all-indian-trending-123":                PortalAllIndian,
		"cms-shared-trending-123":                    PortalShared,
		"continue-watching-kannada-123":              PortalKannada,
		"continue-watching-all-indian-languages-123": PortalAllIndian,
		"old-trending-123":                           PortalShared,
	} {
		if got := SectionPortal(slug); got != want {
			t.Errorf("%s: got %s want %s", slug, got, want)
		}
	}
}

func TestPortalMatchesLanguage(t *testing.T) {
	for _, tc := range []struct {
		portal, language string
		want             bool
	}{
		{PortalKannada, "kn", true}, {PortalKannada, "Kannada", true},
		{PortalKannada, "hi", false}, {PortalAllIndian, "te", true},
		{PortalAllIndian, "kn", false}, {PortalAllIndian, "", false},
		{PortalShared, "", true}, {PortalShared, "kn", true},
	} {
		if got := PortalMatchesLanguage(tc.portal, tc.language); got != tc.want {
			t.Errorf("%s %s: got %t", tc.portal, tc.language, got)
		}
	}
}
