package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

func AdminCreateCategoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var b map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	name, _ := b["name"].(string)
	slug, _ := b["slug"].(string)
	if slug == "" { slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "-")) }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	var id int64
	err = sqlDB.QueryRow(`INSERT INTO categories (name, slug, is_active, display_order, image_url, description) VALUES ($1,$2,COALESCE($3,true),COALESCE($4,0),$5,$6) RETURNING id`,
		name, slug, b["is_active"], b["display_order"], b["image_url"], b["description"]).Scan(&id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); w.WriteHeader(201); json.NewEncoder(w).Encode(map[string]interface{}{"id":id})
}
func AdminUpdateCategoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	var b map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`UPDATE categories SET name=COALESCE($1,name), slug=COALESCE($2,slug), is_active=COALESCE($3,is_active), display_order=COALESCE($4,display_order), image_url=COALESCE($5,image_url), description=COALESCE($6,description) WHERE id=$7`,
		b["name"], b["slug"], b["is_active"], b["display_order"], b["image_url"], b["description"], id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"updated"})
}
func AdminDeleteCategoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`DELETE FROM categories WHERE id=$1`, id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"deleted"})
}

func AdminCreateGenreHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var b map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	name, _ := b["name"].(string)
	slug, _ := b["slug"].(string)
	if slug == "" { slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "-")) }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	var id int64
	err = sqlDB.QueryRow(`INSERT INTO genres (name, slug, is_active, display_order) VALUES ($1,$2,COALESCE($3,true),COALESCE($4,0)) RETURNING id`, name, slug, b["is_active"], b["display_order"]).Scan(&id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); w.WriteHeader(201); json.NewEncoder(w).Encode(map[string]interface{}{"id":id})
}
func AdminUpdateGenreHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	var b map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`UPDATE genres SET name=COALESCE($1,name), slug=COALESCE($2,slug), is_active=COALESCE($3,is_active), display_order=COALESCE($4,display_order) WHERE id=$5`, b["name"], b["slug"], b["is_active"], b["display_order"], id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"updated"})
}
func AdminDeleteGenreHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`DELETE FROM genres WHERE id=$1`, id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"deleted"})
}

func AdminListLanguagesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	rows, err := sqlDB.Query(`SELECT id, name, code, COALESCE(native_name,''), COALESCE(is_active,true), COALESCE(is_default,false), COALESCE(display_order,0) FROM languages ORDER BY display_order, name`)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	defer rows.Close()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64; var name, code, native string; var active, def bool; var order int
		if err := rows.Scan(&id,&name,&code,&native,&active,&def,&order); err != nil { continue }
		out = append(out, map[string]interface{}{"id":id,"name":name,"code":code,"native_name":native,"is_active":active,"is_default":def,"display_order":order})
	}
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"languages": out})
}
func AdminCreateLanguageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var b map[string]interface{}; if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	var id int64
	err = sqlDB.QueryRow(`INSERT INTO languages (name, code, native_name, is_active, is_default, display_order) VALUES ($1,$2,$3,COALESCE($4,true),COALESCE($5,false),COALESCE($6,0)) RETURNING id`,
		b["name"], b["code"], b["native_name"], b["is_active"], b["is_default"], b["display_order"]).Scan(&id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); w.WriteHeader(201); json.NewEncoder(w).Encode(map[string]interface{}{"id":id})
}
func AdminUpdateLanguageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	var b map[string]interface{}; if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`UPDATE languages SET name=COALESCE($1,name), code=COALESCE($2,code), native_name=COALESCE($3,native_name), is_active=COALESCE($4,is_active), is_default=COALESCE($5,is_default), display_order=COALESCE($6,display_order) WHERE id=$7`,
		b["name"], b["code"], b["native_name"], b["is_active"], b["is_default"], b["display_order"], id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"updated"})
}
func AdminDeleteLanguageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`DELETE FROM languages WHERE id=$1`, id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"deleted"})
}

func AdminListContentTypesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet { http.Error(w, "method not allowed", 405); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	rows, err := sqlDB.Query(`SELECT id, COALESCE(name,''), COALESCE(title,''), slug, COALESCE(is_active,true), COALESCE(display_order,0) FROM content_types ORDER BY display_order, id`)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	defer rows.Close()
	out := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64; var name, title, slug string; var active bool; var order int
		if err := rows.Scan(&id,&name,&title,&slug,&active,&order); err != nil { continue }
		out = append(out, map[string]interface{}{"id":id,"name":name,"title":title,"slug":slug,"is_active":active,"display_order":order})
	}
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"content_types": out})
}
func AdminCreateContentTypeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "method not allowed", 405); return }
	var b map[string]interface{}; if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	name, _ := b["name"].(string); slug, _ := b["slug"].(string)
	if slug == "" { slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "-")) }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	var id int64
	err = sqlDB.QueryRow(`INSERT INTO content_types (name, title, slug, is_active, display_order, description) VALUES ($1,$2,$3,COALESCE($4,true),COALESCE($5,0),$6) RETURNING id`,
		name, b["title"], slug, b["is_active"], b["display_order"], b["description"]).Scan(&id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); w.WriteHeader(201); json.NewEncoder(w).Encode(map[string]interface{}{"id":id})
}
func AdminUpdateContentTypeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	var b map[string]interface{}; if err := json.NewDecoder(r.Body).Decode(&b); err != nil { http.Error(w, "invalid JSON", 400); return }
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`UPDATE content_types SET name=COALESCE($1,name), title=COALESCE($2,title), slug=COALESCE($3,slug), is_active=COALESCE($4,is_active), display_order=COALESCE($5,display_order) WHERE id=$6`,
		b["name"], b["title"], b["slug"], b["is_active"], b["display_order"], id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"updated"})
}
func AdminDeleteContentTypeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete { http.Error(w, "method not allowed", 405); return }
	id := r.URL.Path[strings.LastIndex(r.URL.Path,"/")+1:]
	sqlDB, err := getSQLDB(); if err != nil { http.Error(w, "database not available", 500); return }
	_, err = sqlDB.Exec(`DELETE FROM content_types WHERE id=$1`, id)
	if err != nil { http.Error(w, "database query error: "+err.Error(), 500); return }
	w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]interface{}{"id":id,"status":"deleted"})
}

func AdminCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { AdminCreateCategoryHandler(w,r); return }
	AdminListCategoriesHandler(w,r)
}
func AdminCategoryItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete { AdminDeleteCategoryHandler(w,r); return }
	if r.Method == http.MethodPut || r.Method == http.MethodPatch { AdminUpdateCategoryHandler(w,r); return }
	http.Error(w, "method not allowed", 405)
}
func AdminGenresHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { AdminCreateGenreHandler(w,r); return }
	AdminListGenresHandler(w,r)
}
func AdminGenreItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete { AdminDeleteGenreHandler(w,r); return }
	if r.Method == http.MethodPut || r.Method == http.MethodPatch { AdminUpdateGenreHandler(w,r); return }
	http.Error(w, "method not allowed", 405)
}
func AdminLanguagesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { AdminCreateLanguageHandler(w,r); return }
	AdminListLanguagesHandler(w,r)
}
func AdminLanguageItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete { AdminDeleteLanguageHandler(w,r); return }
	if r.Method == http.MethodPut || r.Method == http.MethodPatch { AdminUpdateLanguageHandler(w,r); return }
	http.Error(w, "method not allowed", 405)
}
func AdminContentTypesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { AdminCreateContentTypeHandler(w,r); return }
	AdminListContentTypesHandler(w,r)
}
func AdminContentTypeItemHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete { AdminDeleteContentTypeHandler(w,r); return }
	if r.Method == http.MethodPut || r.Method == http.MethodPatch { AdminUpdateContentTypeHandler(w,r); return }
	http.Error(w, "method not allowed", 405)
}
