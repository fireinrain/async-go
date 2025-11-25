package async_go

import "context"

// AwaitAny 普通版
func AwaitAny[T any](tasks ...func() (T, error)) (T, error) {
	ch := make(chan Result[T], len(tasks))
	for _, task := range tasks {
		go func(t func() (T, error)) {
			r, e := t()
			select {
			case ch <- Result[T]{Val: r, Err: e}:
			default:
			}
		}(task)
	}
	out := <-ch
	return out.Val, out.Err
}

// AwaitAnyCtx 带 context
func AwaitAnyCtx[T any](ctx context.Context, tasks ...func(context.Context) (T, error)) (T, error) {
	ch := make(chan Result[T], len(tasks))
	for _, task := range tasks {
		go func(t func(context.Context) (T, error)) {
			r, e := t(ctx)
			select {
			case ch <- Result[T]{Val: r, Err: e}:
			default:
			}
		}(task)
	}
	select {
	case out := <-ch:
		return out.Val, out.Err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}
