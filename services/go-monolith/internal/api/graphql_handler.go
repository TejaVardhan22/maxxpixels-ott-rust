package api

import (
	"encoding/json"
	"io"
	"net/http"
)

// GraphQLHandler responds to GET/POST /api/v1/graphql
func GraphQLHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	// Read query from query param or body
	var query string
	if r.Method == http.MethodGet {
		query = r.URL.Query().Get("query")
	} else {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", 400)
			return
		}
		var payload struct {
			Query string `json:"query"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "invalid JSON payload", 400)
			return
		}
		query = payload.Query
	}

	if query == "" {
		http.Error(w, "query parameter required", 400)
		return
	}

	// Return a simple GraphQL response (placeholder for full implementation)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": map[string]interface{}{
			"query_received": query,
			"message":        "GraphQL endpoint is operational",
			"status":         "ready",
		},
	})
}

// GraphQLPlaygroundHandler responds to GET /api/v1/graphql/playground
func GraphQLPlaygroundHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`<!DOCTYPE html>
<html>
<head>
  <title>MaxxPixels GraphQL Playground</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/graphql-playground-react/build/static/css/index.css" />
  <link rel="shortcut icon" href="https://cdn.jsdelivr.net/npm/graphql-playground-react/build/favicon.png" />
  <script src="https://cdn.jsdelivr.net/npm/graphql-playground-react/build/static/js/middleware.js"></script>
</head>
<body>
  <div id="root"></div>
  <script>
    window.addEventListener('DOMContentLoaded', () => {
      const root = document.getElementById('root');
      root.innerHTML = '<h1>GraphQL Playground</h1><p>Use the GraphQL Playground CDN to interact with the API.</p>';
    });
  </script>
</body>
</html>`))
}

