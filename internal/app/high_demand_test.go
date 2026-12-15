package app

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestHighDemandRetryDecision 核对高负载重试次数的判定：0 关闭，达到上限后 exhausted
func TestHighDemandRetryDecision(t *testing.T) {
	cases := []struct {
		retries, limit int
		retry          bool
		exhausted      bool
	}{
		{0, 0, false, false},
		{3, 0, false, false},
		{0, 1, true, false},
		{1, 1, false, true},
		{2, 3, true, false},
		{3, 3, false, true},
		{5, 3, false, true},
	}
	for _, tc := range cases {
		retry, exhausted := highDemandRetryDecision(tc.retries, tc.limit)
		if retry != tc.retry || exhausted != tc.exhausted {
			t.Errorf("highDemandRetryDecision(%d, %d) = (%v, %v), want (%v, %v)", tc.retries, tc.limit, retry, exhausted, tc.retry, tc.exhausted)
		}
	}
}

// TestHighDemandRetryError 核对重试次数用尽后的 424 错误：状态码、文案与错误链
func TestHighDemandRetryError(t *testing.T) {
	inner := errors.New("AI Studio GenerateContent 返回 HTTP 503、协议错误码 14: This model is currently experiencing high demand.")
	err := &highDemandRetryError{err: inner, retries: 3}
	if got := err.HTTPStatus(); got != http.StatusFailedDependency {
		t.Errorf("HTTPStatus = %d, want %d", got, http.StatusFailedDependency)
	}
	if !strings.Contains(err.Error(), "重试 3 次后失败") {
		t.Errorf("Error() = %q，缺少重试次数提示", err.Error())
	}
	if !errors.Is(err, inner) {
		t.Error("Unwrap 未保留原因")
	}
	if err.PublicReason() != err.Error() {
		t.Errorf("PublicReason = %q, want %q", err.PublicReason(), err.Error())
	}
}

// TestHighDemandRetryWaitJitter 核对重试等待在基础时长上下 20% 内浮动，基础为 0 时不等待
func TestHighDemandRetryWaitJitter(t *testing.T) {
	service := &trackedService{}
	service.highDemandRetryDelay.Store(int64(3 * time.Second))
	for range 500 {
		wait := service.highDemandRetryWait()
		if wait < 2400*time.Millisecond || wait > 3600*time.Millisecond {
			t.Fatalf("wait = %v，超出 3s 的 ±20%% 范围", wait)
		}
	}
	service.highDemandRetryDelay.Store(0)
	if got := service.highDemandRetryWait(); got != 0 {
		t.Errorf("基础时长为 0 时 wait = %v, want 0", got)
	}
}

// TestWaitHighDemandRetry 核对等待在上下文取消时立即返回
func TestWaitHighDemandRetry(t *testing.T) {
	service := &trackedService{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()
	started := time.Now()
	if err := service.waitHighDemandRetry(ctx, 5*time.Second); !errors.Is(err, ctx.Err()) {
		t.Errorf("err = %v, want context canceled", err)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Errorf("取消后仍等待了 %v", elapsed)
	}
	if err := service.waitHighDemandRetry(ctx, 0); err != nil {
		t.Errorf("0 等待返回 %v", err)
	}
}
