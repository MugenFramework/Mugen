package db

import (
	"database/sql"
	"strconv"
)

// Operator event kinds (Phase 3 timeline).
const (
	OpEventLogin       = "operator_login"
	OpEventLogout      = "operator_logout"
	OpEventTaskCreate  = "task_create"
	OpEventAgentDead   = "agent_mark_dead"
)

const defaultOperatorEventLimit = 500

func (db *DB) OperatorEventAdd(operator, kind, agentID, detail string) (map[string]string, error) {
	at := TaskServerTimeUTC()
	res, err := db.db.Exec(
		`INSERT INTO TS_OperatorEvent (AtUTC, Operator, Kind, AgentID, Detail)
		 VALUES (?,?,?,?,?)`,
		at, operator, kind, agentID, detail,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return map[string]string{
		"EventID":  strconv.FormatInt(id, 10),
		"AtUTC":    at,
		"Operator": operator,
		"Kind":     kind,
		"AgentID":  agentID,
		"Detail":   detail,
	}, nil
}

func (db *DB) OperatorEventList(limit int, agentID string) []map[string]string {
	if limit <= 0 || limit > 2000 {
		limit = defaultOperatorEventLimit
	}
	var (
		rows *sql.Rows
		err  error
	)
	if agentID != "" {
		rows, err = db.db.Query(
			`SELECT EventID, AtUTC, Operator, Kind, COALESCE(AgentID,''), COALESCE(Detail,'')
			 FROM TS_OperatorEvent WHERE AgentID = ? ORDER BY EventID DESC LIMIT ?`,
			agentID, limit,
		)
	} else {
		rows, err = db.db.Query(
			`SELECT EventID, AtUTC, Operator, Kind, COALESCE(AgentID,''), COALESCE(Detail,'')
			 FROM TS_OperatorEvent ORDER BY EventID DESC LIMIT ?`,
			limit,
		)
	}
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []map[string]string
	for rows.Next() {
		var id int64
		var at, operator, kind, agent, detail string
		if err := rows.Scan(&id, &at, &operator, &kind, &agent, &detail); err != nil {
			continue
		}
		out = append(out, map[string]string{
			"EventID":  strconv.FormatInt(id, 10),
			"AtUTC":    at,
			"Operator": operator,
			"Kind":     kind,
			"AgentID":  agent,
			"Detail":   detail,
		})
	}
	return out
}