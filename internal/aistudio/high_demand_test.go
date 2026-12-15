package aistudio

import (
	"fmt"
	"net/http"
	"testing"
)

// TestHighDemandError 核对高负载错误的识别：仅 HTTP 503 且协议错误码 14 或提示高负载时成立
func TestHighDemandError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{
			"code 14",
			&RPCError{Method: "GenerateContent", StatusCode: http.StatusServiceUnavailable, Code: 14,
				Message: "This model is currently experiencing high demand. Spikes in demand are usually temporary. Please try again later."},
			true,
		},
		{"code 14 without message", &RPCError{Method: "GenerateContent", StatusCode: http.StatusServiceUnavailable, Code: 14}, true},
		{"message only", &RPCError{Method: "GenerateContent", StatusCode: http.StatusServiceUnavailable,
			Message: "The model is overloaded right now"}, true},
		{"503 other message", &RPCError{Method: "GenerateContent", StatusCode: http.StatusServiceUnavailable,
			Message: "Service temporarily unavailable"}, false},
		{"quota 429", &RPCError{Method: "GenerateContent", StatusCode: http.StatusTooManyRequests, Code: 8,
			Message: "Resource has been exhausted"}, false},
		{"nil", nil, false},
		{"plain error", fmt.Errorf("boom"), false},
		{"wrapped", fmt.Errorf("wrap: %w", &RPCError{StatusCode: http.StatusServiceUnavailable, Code: 14}), true},
	}
	for _, tc := range cases {
		if got := HighDemandError(tc.err); got != tc.want {
			t.Errorf("%s: HighDemandError = %v, want %v", tc.name, got, tc.want)
		}
	}
}
