package async_go

import (
	"context"
	"time"
)

// Retry 普通版
func Retry[T any](times int, delay time.Duration, task func() (T, error)) (T, error) {
	var lastErr error
	var res T
	for i := 0; i < times; i++ {
		res, lastErr = task()
		if lastErr == nil {
			return res, nil
		}
		time.Sleep(delay)
	}
	return res, lastErr
}

// RetryCtx 带 context
func RetryCtx[T any](ctx context.Context, times int, delay time.Duration, task func(context.Context) (T, error)) (T, error) {
	var lastErr error
	var res T
	for i := 0; i < times; i++ {
		select {
		case <-ctx.Done():
			return res, ctx.Err()
		default:
		}
		res, lastErr = task(ctx)
		if lastErr == nil {
			return res, nil
		}
		select {
		case <-ctx.Done():
			return res, ctx.Err()
		case <-time.After(delay):
		}
	}
	return res, lastErr
}
