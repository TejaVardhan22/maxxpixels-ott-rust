package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
)

// MarketingListAgentsHandler responds to GET /api/v1/marketing/agents
func MarketingListAgentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, COALESCE(agent_code,''), COALESCE(full_name,''), COALESCE(email,''), COALESCE(mobile_number,''), COALESCE(status,''), created_at FROM marketing_agents ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, "database query error: "+err.Error(), 500)
		return
	}
	defer rows.Close()

	agents := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id int64
		var agentCode, name, email, phone, status string
		var createdAt sql.NullTime
		if err := rows.Scan(&id, &agentCode, &name, &email, &phone, &status, &createdAt); err != nil {
			continue
		}
		agents = append(agents, map[string]interface{}{
			"id": id, "agent_code": agentCode, "name": name, "full_name": name, "email": email, "phone": phone, "mobile_number": phone,
			"status": status, "is_active": status == "ACTIVE", "created_at": createdAt.Time,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"agents": agents,
	})
}

// MarketingCreateAgentHandler responds to POST /api/v1/marketing/agents
func MarketingCreateAgentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var body struct {
		Name   string `json:"name"`
		Email  string `json:"email"`
		Phone  string `json:"phone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid JSON payload", 400)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var id int64
	err = sqlDB.QueryRow(
		`INSERT INTO marketing_agents (name, email, phone, is_active, created_at)
		 VALUES ($1, $2, $3, true, NOW())
		 RETURNING id`,
		body.Name, body.Email, body.Phone,
	).Scan(&id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create agent: %v", err), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"name":   body.Name,
		"email":  body.Email,
		"phone":  body.Phone,
		"status": "created",
	})
}

// MarketingListMembersHandler responds to GET /api/v1/marketing/members
func MarketingListMembersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	rows, err := sqlDB.Query("SELECT id, agent_id, member_id, joined_at FROM marketing_agent_members ORDER BY joined_at DESC LIMIT 50")
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}
	defer rows.Close()

	var members []map[string]interface{}
	for rows.Next() {
		var id, agentID, memberID int64
		var joinedAt string
		if err := rows.Scan(&id, &agentID, &memberID, &joinedAt); err != nil {
			continue
		}
		members = append(members, map[string]interface{}{
			"id":         id,
			"agent_id":   agentID,
			"member_id":  memberID,
			"joined_at":  joinedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"members": members,
	})
}

// MarketingValidateHandler responds to GET /api/v1/marketing/validate
func MarketingValidateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", 405)
		return
	}

	agentID := r.URL.Query().Get("agent_id")
	memberID := r.URL.Query().Get("member_id")

	sqlDB, err := getSQLDB()
	if err != nil {
		http.Error(w, "database not available", 500)
		return
	}

	var exists bool
	err = sqlDB.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM marketing_agent_members WHERE agent_id = $1 AND member_id = $2)",
		agentID, memberID,
	).Scan(&exists)
	if err != nil {
		http.Error(w, "database query error", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id":   agentID,
		"member_id":  memberID,
		"valid":      exists,
	})
}
