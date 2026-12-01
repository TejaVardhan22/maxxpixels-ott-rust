package api

import (
	"encoding/json"
	"net/http"
)

func LiveChannelsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	sqlDB, err := getSQLDB()
	if err != nil { http.Error(w, "database not available", 500); return }
	rows, err := sqlDB.Query(`SELECT id, COALESCE(name,''), COALESCE(slug,''), COALESCE(stream_url,''), COALESCE(status,''), COALESCE(logo_url,'') FROM live_channels ORDER BY id DESC`)
	if err != nil { w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"channels": []interface{}{}}); return }
	defer rows.Close()
	channels := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64; var name, slug, streamURL, status, logo string
		if err := rows.Scan(&id, &name, &slug, &streamURL, &status, &logo); err != nil { continue }
		channels = append(channels, map[string]interface{}{"id":id,"name":name,"slug":slug,"stream_url":streamURL,"status":status,"logo_url":logo})
	}
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"channels":channels})
}

func LiveEventsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	sqlDB, err := getSQLDB()
	if err != nil { http.Error(w, "database not available", 500); return }
	rows, err := sqlDB.Query(`SELECT id, COALESCE(title,''), COALESCE(status,''), COALESCE(stream_url,'') FROM live_events ORDER BY id DESC`)
	if err != nil { w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"events": []interface{}{}}); return }
	defer rows.Close()
	events := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64; var title, status, streamURL string
		if err := rows.Scan(&id, &title, &status, &streamURL); err != nil { continue }
		events = append(events, map[string]interface{}{"id":id,"title":title,"status":status,"stream_url":streamURL})
	}
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"events":events})
}
