package events

import (
	"encoding/json"
	"time"

	"Mugen/pkg/packager"
)

var OperatorTimeline operatorTimeline

type operatorTimeline struct{}

func (operatorTimeline) Snapshot(events []map[string]string) packager.Package {
	encoded := "[]"
	if b, err := json.Marshal(events); err == nil {
		encoded = string(b)
	}
	return packager.Package{
		Head: packager.Head{
			Event: packager.Type.OperatorTimeline.Type,
			Time:  time.Now().Format("02/01/2006 15:04:05"),
		},
		Body: packager.Body{
			SubEvent: packager.Type.OperatorTimeline.Snapshot,
			Info: map[string]any{
				"Events": encoded,
			},
		},
	}
}

func (operatorTimeline) Append(event map[string]string) packager.Package {
	encoded := "{}"
	if b, err := json.Marshal(event); err == nil {
		encoded = string(b)
	}
	return packager.Package{
		Head: packager.Head{
			Event: packager.Type.OperatorTimeline.Type,
			Time:  time.Now().Format("02/01/2006 15:04:05"),
		},
		Body: packager.Body{
			SubEvent: packager.Type.OperatorTimeline.Append,
			Info: map[string]any{
				"Event": encoded,
			},
		},
	}
}