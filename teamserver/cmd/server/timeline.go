package server

import (
	"encoding/json"
	"strings"

	"Mugen/pkg/db"
	"Mugen/pkg/events"
)

func (t *Teamserver) emitOperatorEvent(operator, kind, agentID, detail string) {
	if t == nil || t.DB == nil {
		return
	}
	row, err := t.DB.OperatorEventAdd(operator, kind, agentID, detail)
	if err != nil {
		return
	}
	t.EventBroadcast("", events.OperatorTimeline.Append(row))
}

func (t *Teamserver) emitTaskCreateEvent(operator, taskID, agentID, commandLine string) {
	commandLine = strings.TrimSpace(commandLine)
	if len(commandLine) > 240 {
		commandLine = commandLine[:240] + "..."
	}
	payload, _ := json.Marshal(map[string]string{
		"task_id":  taskID,
		"command":  commandLine,
	})
	t.emitOperatorEvent(operator, db.OpEventTaskCreate, agentID, string(payload))
}