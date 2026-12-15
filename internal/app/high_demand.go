package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"math/rand/v2"
)

// highDemandJitter 是上游高负载重试等待时长的随机浮动比例：在基础时长上下各 20% 内浮动
const highDemandJitter = 0.2

// highDemandRetryDecision 决定高负载失败后是否继续重试：limit 为设置的重试次数上限，retries 为已重试次数。
// limit <= 0 表示关闭该机制；retries 达到上限时返回 exhausted。
func highDemandRetryDecision(retries, limit int) (retry bool, exhausted bool) {
	if limit <= 0 {
		return false, false
	}
	if retries >= limit {
		return false, true
	}
	return true, false
}

// highDemandRetryError 是上游高负载错误重试次数用尽后交给客户端的 424
type highDemandRetryError struct {
	err     error
	retries int
}

func (err *highDemandRetryError) Error() string {
	return fmt.Sprintf("重试 %d 次后失败：%s", err.retries, err.err.Error())
}

func (err *highDemandRetryError) Unwrap() error { return err.err }

// HTTPStatus 返回 424 Failed Dependency
func (err *highDemandRetryError) HTTPStatus() int { return http.StatusFailedDependency }

// PublicReason 返回写给 API 客户端的失败原因
func (err *highDemandRetryError) PublicReason() string { return err.Error() }

// highDemandRetryWait 返回一次高负载重试前的等待时长：基础时长上下随机浮动 20%
func (service *trackedService) highDemandRetryWait() time.Duration {
	base := time.Duration(service.highDemandRetryDelay.Load())
	if base <= 0 {
		return 0
	}
	factor := 1 - highDemandJitter + rand.Float64()*2*highDemandJitter
	return time.Duration(float64(base) * factor)
}

// waitHighDemandRetry 按高负载重试等待时长等待，ctx 结束时返回其错误
func (service *trackedService) waitHighDemandRetry(ctx context.Context, wait time.Duration) error {
	if wait <= 0 {
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// hasOtherEnabledAccount 判断除 accountID 外是否还有启用的账户
func (service *trackedService) hasOtherEnabledAccount(accountID string) bool {
	for _, id := range service.pool.EnabledAccounts() {
		if id != accountID {
			return true
		}
	}
	return false
}
