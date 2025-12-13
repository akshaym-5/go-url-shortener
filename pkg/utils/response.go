package utils

import "time"

type APIResponse struct {
	Result     any       `json:"result"`
	Error      any       `json:"error"`
	Status     int       `json:"status"`
	ServerTime time.Time `json:"server_time"`
}

func PrepareResponse(result, err any, status int) *APIResponse {
	return &APIResponse{
		Result:     result,
		Error:      err,
		Status:     status,
		ServerTime: time.Now(),
	}
}
