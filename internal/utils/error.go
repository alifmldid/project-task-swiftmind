package utils

import "time"

type ErrorResponse struct {
	Error struct {
		Code    string      `json:"code"`
		Message string      `json:"message"`
		Details interface{} `json:"details,omitempty"`
	} `json:"error"`
}

func NewError(code, message string, details map[string]any) ErrorResponse {
	if details == nil {
		details = map[string]any{}
	}
	if _, ok := details["timestamp"]; !ok {
		details["timestamp"] = time.Now().UTC().Format(time.RFC3339)
	}
	return ErrorResponse{
		Error: struct {
			Code    string      `json:"code"`
			Message string      `json:"message"`
			Details interface{} `json:"details,omitempty"`
		}{Code: code, Message: message, Details: details},
	}
}
