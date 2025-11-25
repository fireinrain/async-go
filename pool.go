package async_go

import "context"

// Pool 普通版
type Pool struct {
	sem chan struct{}
}

func NewPool(limit int) *Pool {
	return &Pool{sem: make(chan struct{}, limit)}
}

func (p *Pool) Submit(task func()) {
	p.sem <- struct{}{}
	go func() {
		defer func() { <-p.sem }()
		task()
	}()
}

// PoolCtx 带 context
type PoolCtx struct {
	sem chan struct{}
}

func NewPoolCtx(limit int) *PoolCtx {
	return &PoolCtx{sem: make(chan struct{}, limit)}
}

func (p *PoolCtx) Submit(ctx context.Context, task func(context.Context)) error {
	select {
	case p.sem <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	go func() {
		defer func() { <-p.sem }()
		task(ctx)
	}()
	return nil
}
