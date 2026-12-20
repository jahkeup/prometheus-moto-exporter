package hnap

import (
	"bytes"
	"encoding/json"
)

// MotoStatusLogResponse is the GetMotoStatusLog HNAP payload.
type MotoStatusLogResponse struct {
	LogList string `json:"MotoStatusLogList"`
	Result  string `json:"GetMotoStatusLogResult"`

	present bool
}

// Supported reports whether the modem returned a usable GetMotoStatusLog
// result. A missing action, empty object, or non-OK result is unsupported.
func (r MotoStatusLogResponse) Supported() bool {
	if !r.present {
		return false
	}
	if r.Result != "" && r.Result != OK {
		return false
	}
	return true
}

// UnmarshalJSON accepts the GetMotoStatusLog object, a Response wrapper, or a
// JSON-encoded string of either form.
func (r *MotoStatusLogResponse) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}

	if data[0] == '"' {
		var encoded string
		if err := json.Unmarshal(data, &encoded); err != nil {
			return err
		}
		return r.UnmarshalJSON([]byte(encoded))
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if inner, ok := raw["GetMotoStatusLogResponse"]; ok {
		return r.UnmarshalJSON(inner)
	}
	if inner, ok := raw[GetMotoStatusLog]; ok {
		return r.UnmarshalJSON(inner)
	}
	if inner, ok := raw[GetMotoStatusLog+"Response"]; ok {
		return r.UnmarshalJSON(inner)
	}

	_, hasList := raw["MotoStatusLogList"]
	_, hasResult := raw["GetMotoStatusLogResult"]
	if !hasList && !hasResult {
		return nil
	}

	type plain struct {
		LogList string `json:"MotoStatusLogList"`
		Result  string `json:"GetMotoStatusLogResult"`
	}
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	r.LogList = p.LogList
	r.Result = p.Result
	r.present = true
	return nil
}
