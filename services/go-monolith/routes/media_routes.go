package routes

import (
	"net/http"

	"github.com/maxxpixels/go-monolith/internal/controller"
	mediastreamer "github.com/maxxpixels/go-monolith/internal/media-streamer"
	"github.com/maxxpixels/go-monolith/internal/wire"
)

func registerMediaRoutes(r *http.ServeMux, c *wire.Container) {
	sth := c.StorageHandler
	mc := c.MediaController

	// Storage Upload & Bunny Serve
	r.HandleFunc("POST /api/v1/admin/producers/documents", sth.UploadProducerDocument)
	r.HandleFunc("/api/v1/admin/producers/documents/{path...}", sth.ServeProducerDocument)
	for _, pfx := range []string{"/api/v1/admin/storage", "/api/admin/storage", "/admin/storage", "/api/v1/storage", "/api/storage", "/storage"} {
		r.HandleFunc(pfx+"/upload", sth.Upload)
		r.HandleFunc(pfx+"/upload-video", sth.Upload)
		r.HandleFunc(pfx+"/upload-async", sth.Upload)
		r.HandleFunc(pfx+"/direct-upload-token", sth.DirectVideoUploadToken)
	}
	for _, pfx := range []string{"/api/v1/bunny/{path...}", "/api/bunny/{path...}", "/bunny/{path...}"} {
		r.HandleFunc(pfx, sth.ServeBunnyFile)
	}

	// Public Media Serving
	r.HandleFunc("/uploads/{folder}/{file_name}", sth.ServeMedia(""))
	r.HandleFunc("/uploads/{file_name}", sth.ServeMedia(""))
	r.HandleFunc("/uploads/{path...}", sth.ServeMedia(""))
	r.HandleFunc("/api/v1/uploads/{folder}/{file_name}", sth.ServeMedia(""))
	r.HandleFunc("/api/v1/uploads/{file_name}", sth.ServeMedia(""))
	r.HandleFunc("/api/v1/uploads/{path...}", sth.ServeMedia(""))
	r.HandleFunc("/storage/{folder}/{file_name}", sth.ServeMedia(""))
	r.HandleFunc("/api/v1/storage/{folder}/{file_name}", sth.ServeMedia(""))
	r.HandleFunc("/posters/{file_name}", sth.ServeMedia("posters"))
	r.HandleFunc("/api/v1/posters/{file_name}", sth.ServeMedia("posters"))
	r.HandleFunc("/banners/{file_name}", sth.ServeMedia("banners"))
	r.HandleFunc("/api/v1/banners/{file_name}", sth.ServeMedia("banners"))
	r.HandleFunc("/branding/{file_name}", sth.ServeMedia("branding"))
	r.HandleFunc("/api/v1/branding/{file_name}", sth.ServeMedia("branding"))

	// Games Service Reverse Proxy
	if gamesProxy := controller.NewGamesProxyHandler(); gamesProxy != nil {
		for _, pfx := range []string{"/api/v1/games/", "/api/games/", "/games/", "/api/v1/games", "/api/games", "/games"} {
			r.Handle(pfx, gamesProxy)
		}
	}

	// Zero-Disk GDrive -> Bunny Media Streamer & SSE Jobs
	r.HandleFunc("/api/stream-gdrive", mc.StreamGDrive)
	r.HandleFunc("/api/jobs/", mc.JobStatusOrSSE)
	r.HandleFunc("/api/jobs", mc.ListJobs)

	// Google Drive OAuth & Browse Routes
	mediastreamer.RegisterGDriveOAuthRoutes(r, c.Cfg)
}
