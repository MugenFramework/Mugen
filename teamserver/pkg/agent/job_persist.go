package agent

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
)

type jobWireDTO struct {
	Command     uint32        `json:"c"`
	RequestID   uint32        `json:"r"`
	CommandLine string        `json:"cl,omitempty"`
	TaskID      string        `json:"tid,omitempty"`
	Created     string        `json:"cr,omitempty"`
	Payload     []byte        `json:"p,omitempty"`
	Data        []jobWireItem `json:"d,omitempty"`
}

type jobWireItem struct {
	Type string          `json:"t"`
	Raw  json.RawMessage `json:"v"`
}

// MarshalJob encodes a Job for SQLite replay after teamserver restart.
func MarshalJob(job Job) (string, error) {
	dto := jobWireDTO{
		Command:     job.Command,
		RequestID:   job.RequestID,
		CommandLine: job.CommandLine,
		TaskID:      job.TaskID,
		Created:     job.Created,
		Payload:     append([]byte(nil), job.Payload...),
	}
	for _, item := range job.Data {
		wi, err := encodeJobDataItem(item)
		if err != nil {
			return "", err
		}
		dto.Data = append(dto.Data, wi)
	}
	b, err := json.Marshal(dto)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// UnmarshalJob decodes a Job previously stored with MarshalJob.
func UnmarshalJob(wire string) (Job, error) {
	var dto jobWireDTO
	raw, err := base64.StdEncoding.DecodeString(wire)
	if err != nil {
		return Job{}, err
	}
	if err := json.Unmarshal(raw, &dto); err != nil {
		return Job{}, err
	}
	job := Job{
		Command:     dto.Command,
		RequestID:   dto.RequestID,
		CommandLine: dto.CommandLine,
		TaskID:      dto.TaskID,
		Created:     dto.Created,
		Payload:     append([]byte(nil), dto.Payload...),
	}
	for _, wi := range dto.Data {
		v, err := decodeJobDataItem(wi)
		if err != nil {
			return Job{}, err
		}
		job.Data = append(job.Data, v)
	}
	return job, nil
}

func encodeJobDataItem(item interface{}) (jobWireItem, error) {
	switch v := item.(type) {
	case int:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "int", Raw: b}, nil
	case int16:
		b, _ := json.Marshal(int(v))
		return jobWireItem{Type: "int16", Raw: b}, nil
	case int32:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "int32", Raw: b}, nil
	case int64:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "int64", Raw: b}, nil
	case uint16:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "uint16", Raw: b}, nil
	case uint32:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "uint32", Raw: b}, nil
	case uint64:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "uint64", Raw: b}, nil
	case string:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "string", Raw: b}, nil
	case []byte:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "bytes", Raw: b}, nil
	case byte:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "byte", Raw: b}, nil
	case bool:
		b, _ := json.Marshal(v)
		return jobWireItem{Type: "bool", Raw: b}, nil
	default:
		return jobWireItem{}, fmt.Errorf("unsupported job data type %T", item)
	}
}

func decodeJobDataItem(wi jobWireItem) (interface{}, error) {
	switch wi.Type {
	case "int":
		var v int
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "int16":
		var v int
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return int16(v), nil
	case "int32":
		var v int32
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "int64":
		var v int64
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "uint16":
		var v uint16
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "uint32":
		var v uint32
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "uint64":
		var v uint64
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "string":
		var v string
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "bytes":
		var v []byte
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "byte":
		var v byte
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	case "bool":
		var v bool
		if err := json.Unmarshal(wi.Raw, &v); err != nil {
			return nil, err
		}
		return v, nil
	default:
		return nil, fmt.Errorf("unknown job wire data type %q", wi.Type)
	}
}