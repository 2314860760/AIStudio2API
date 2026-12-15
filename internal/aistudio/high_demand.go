package aistudio

import (
	"errors"
	"net/http"
	"strings"
)

// HighDemandError 判断 err 是否为上游高负载错误：HTTP 503、协议错误码 14，
// 消息提示模型当前需求过高、稍后再试（如 This model is currently experiencing high demand）。
func HighDemandError(err error) bool {
	var rpcError *RPCError
	if !errors.As(err, &rpcError) {
		return false
	}
	if rpcError.StatusCode != http.StatusServiceUnavailable {
		return false
	}
	if rpcError.Code == 14 {
		return true
	}
	message := strings.ToLower(rpcError.Message)
	return strings.Contains(message, "high demand") || strings.Contains(message, "overloaded")
}
