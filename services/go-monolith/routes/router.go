package routes

import (
	"net/http"

	"github.com/maxxpixels/go-monolith/internal/wire"
)

// RegisterAll declaratively mounts every domain's routes onto a single ServeMux.
// Zero database queries or business logic live in the routes package.
func RegisterAll(c *wire.Container) *http.ServeMux {
	r := http.NewServeMux()

	registerAuthRoutes(r, c)
	registerCatalogRoutes(r, c)
	registerPlaybackRoutes(r, c)
	registerCommerceRoutes(r, c)
	registerAdminRoutes(r, c)
	registerProducerRoutes(r, c)
	registerMediaRoutes(r, c)

	return r
}
