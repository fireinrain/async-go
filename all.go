package async_go

import (
	"context"
	"sync"
)

// AwaitAll 普通版
func AwaitAll[T any](tasks ...func() (T, error)) ([]T, error) {
	n := len(tasks)
	results := make([]T, n)
	var wg sync.WaitGroup
	wg.Add(n)
	errCh := make(chan error, 1)
	for i := range tasks {
		i := i
		go func() {
			defer wg.Done()
			res, err := tasks[i]()
			if err != nil {
				select {
				case errCh <- err:
				default:
				}
				return
			}
			results[i] = res
		}()
	}
	wg.Wait()
	select {
	case err := <-errCh:
		var zero []T
		return zero, err
	default:
		return results, nil
	}
}

// AwaitAllCtx 带 context
func AwaitAllCtx[T any](ctx context.Context, tasks ...func(context.Context) (T, error)) ([]T, error) {
	n := len(tasks)
	results := make([]T, n)
	var wg sync.WaitGroup
	wg.Add(n)
	errCh := make(chan error, 1)
	for i := range tasks {
		i := i
		go func() {
			defer wg.Done()
			res, err := tasks[i](ctx)
			if err != nil {
				select {
				case errCh <- err:
				default:
				}
				return
			}
			results[i] = res
		}()
	}
	waitCh := make(chan struct{})
	go func() { wg.Wait(); close(waitCh) }()
	select {
	case <-ctx.Done():
		var zero []T
		return zero, ctx.Err()
	case err := <-errCh:
		var zero []T
		return zero, err
	case <-waitCh:
		return results, nil
	}
}
