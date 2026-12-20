package repository

import "strings"

// Portal scope is encoded in the existing unique section slug so this feature
// does not require a schema change on the restricted production database.
const (
	PortalShared    = "SHARED"
	PortalKannada   = "KANNADA"
	PortalAllIndian = "ALL_INDIAN"
)

func SectionPortal(slug string) string {
	slug = strings.ToLower(strings.TrimSpace(slug))
	switch {
	case strings.HasPrefix(slug, "cms-kannada-"), strings.HasPrefix(slug, "continue-watching-kannada"):
		return PortalKannada
	case strings.HasPrefix(slug, "cms-all-indian-"), strings.HasPrefix(slug, "continue-watching-all-indian-languages"):
		return PortalAllIndian
	default:
		return PortalShared
	}
}

func PortalMatchesLanguage(scope, code string) bool {
	code = strings.ToLower(strings.TrimSpace(code))
	kn := code == "kn" || code == "kan" || code == "kannada"
	switch scope {
	case PortalKannada:
		return kn
	case PortalAllIndian:
		return code != "" && !kn
	default:
		return true
	}
}
