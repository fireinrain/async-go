package async_go

import (
	"context"
	"errors"
	"time"
)

// Result 用于泛型返回
type Result[T any] struct {
	Val T
	Err error
}

// Await 普通版
func Await[T any](task func() (T, error)) (T, error) {
	ch := make(chan Result[T], 1)
	go func() {
		r, e := task()
		ch <- Result[T]{Val: r, Err: e}
	}()
	out := <-ch
	return out.Val, out.Err
}

// AwaitTimeout 普通版
func AwaitTimeout[T any](timeout time.Duration, task func() (T, error)) (T, error) {
	ch := make(chan Result[T], 1)
	go func() {
		r, e := task()
		ch <- Result[T]{Val: r, Err: e}
	}()
	select {
	case out := <-ch:
		return out.Val, out.Err
	case <-time.After(timeout):
		var zero T
		return zero, errors.New("await: timeout")
	}
}

// AwaitCtx 带 context
func AwaitCtx[T any](ctx context.Context, task func(context.Context) (T, error)) (T, error) {
	ch := make(chan Result[T], 1)
	go func() {
		r, e := task(ctx)
		ch <- Result[T]{Val: r, Err: e}
	}()
	select {
	case out := <-ch:
		return out.Val, out.Err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

// AwaitTimeoutCtx 带 context + 超时
func AwaitTimeoutCtx[T any](ctx context.Context, timeout time.Duration, task func(context.Context) (T, error)) (T, error) {
	ctx2, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return AwaitCtx(ctx2, task)
}
