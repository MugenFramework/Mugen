package db

import "time"

// TaskServerTimeLayout is the UTC timestamp written to TS_TaskHistory and task WS events.
const TaskServerTimeLayout = "02/01/2006 15:04:05"

// TaskServerTimeUTC returns the authoritative teamserver clock for task rows.
func TaskServerTimeUTC() string {
	return time.Now().UTC().Format(TaskServerTimeLayout)
}