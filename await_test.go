package async_go

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestAwait(t *testing.T) {
	res, err := Await(func() (int, error) {
		return 42, nil
	})
	if err != nil || res != 42 {
		t.Fatalf("Await failed, res=%v, err=%v", res, err)
	}

	// 测试错误返回
	_, err = Await(func() (int, error) {
		return 0, errors.New("fail")
	})
	if err == nil {
		t.Fatal("Await expected error")
	}
}

func TestAwaitTimeout(t *testing.T) {
	// 正常返回
	res, err := AwaitTimeout(100*time.Millisecond, func() (string, error) {
		return "ok", nil
	})
	if err != nil || res != "ok" {
		t.Fatal("AwaitTimeout normal failed")
	}

	// 超时返回
	_, err = AwaitTimeout(50*time.Millisecond, func() (string, error) {
		time.Sleep(100 * time.Millisecond)
		return "fail", nil
	})
	if err == nil {
		t.Fatal("AwaitTimeout expected timeout error")
	}
}

func TestAwaitCtx(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// 正常返回
	res, err := AwaitCtx(context.Background(), func(ctx context.Context) (string, error) {
		return "hello", nil
	})
	if err != nil || res != "hello" {
		t.Fatal("AwaitCtx normal failed")
	}

	// ctx 超时
	_, err = AwaitCtx(ctx, func(ctx context.Context) (string, error) {
		time.Sleep(100 * time.Millisecond)
		return "fail", nil
	})
	if err == nil {
		t.Fatal("AwaitCtx expected context timeout")
	}
}

func TestAwaitTimeoutCtx(t *testing.T) {
	ctx := context.Background()

	// 正常返回
	res, err := AwaitTimeoutCtx(ctx, 50*time.Millisecond, func(ctx context.Context) (int, error) {
		return 99, nil
	})
	if err != nil || res != 99 {
		t.Fatal("AwaitTimeoutCtx normal failed")
	}

	// 超时返回
	_, err = AwaitTimeoutCtx(ctx, 20*time.Millisecond, func(ctx context.Context) (int, error) {
		time.Sleep(50 * time.Millisecond)
		return 0, nil
	})
	if err == nil {
		t.Fatal("AwaitTimeoutCtx expected timeout")
	}
}

func TestAwaitAll(t *testing.T) {
	tasks := []func() (int, error){
		func() (int, error) { return 1, nil },
		func() (int, error) { return 2, nil },
	}
	res, err := AwaitAll(tasks...)
	if err != nil || len(res) != 2 || res[0] != 1 || res[1] != 2 {
		t.Fatal("AwaitAll failed")
	}

	// 测试错误返回
	tasksErr := []func() (int, error){
		func() (int, error) { return 0, errors.New("fail") },
		func() (int, error) { return 2, nil },
	}
	_, err = AwaitAll(tasksErr...)
	if err == nil {
		t.Fatal("AwaitAll expected error")
	}
}

func TestAwaitAllCtx(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	tasks := []func(context.Context) (int, error){
		func(ctx context.Context) (int, error) { return 1, nil },
		func(ctx context.Context) (int, error) { return 2, nil },
	}
	res, err := AwaitAllCtx(ctx, tasks...)
	if err != nil || len(res) != 2 || res[0] != 1 || res[1] != 2 {
		t.Fatal("AwaitAllCtx failed")
	}

	// 超时返回
	tasksSlow := []func(context.Context) (int, error){
		func(ctx context.Context) (int, error) {
			time.Sleep(100 * time.Millisecond)
			return 1, nil
		},
	}
	_, err = AwaitAllCtx(ctx, tasksSlow...)
	if err == nil {
		t.Fatal("AwaitAllCtx expected timeout")
	}
}

func TestAwaitAny(t *testing.T) {
	tasks := []func() (int, error){
		func() (int, error) { time.Sleep(50 * time.Millisecond); return 1, nil },
		func() (int, error) { return 2, nil },
	}
	res, err := AwaitAny(tasks...)
	if err != nil || res != 2 {
		t.Fatal("AwaitAny failed")
	}
}

func TestAwaitAnyCtx(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	tasks := []func(context.Context) (int, error){
		func(ctx context.Context) (int, error) { time.Sleep(100 * time.Millisecond); return 1, nil },
		func(ctx context.Context) (int, error) { return 2, nil },
	}
	res, err := AwaitAnyCtx(ctx, tasks...)
	if err != nil || res != 2 {
		t.Fatal("AwaitAnyCtx failed")
	}

	// ctx 超时
	ctx2, cancel2 := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel2()
	tasksSlow := []func(context.Context) (int, error){
		func(ctx context.Context) (int, error) { time.Sleep(50 * time.Millisecond); return 1, nil },
	}
	_, err = AwaitAnyCtx(ctx2, tasksSlow...)
	if err == nil {
		t.Fatal("AwaitAnyCtx expected context timeout")
	}
}

func TestPool(t *testing.T) {
	pool := NewPool(2)
	done := make(chan struct{}, 2)
	pool.Submit(func() { done <- struct{}{} })
	pool.Submit(func() { done <- struct{}{} })

	time.Sleep(50 * time.Millisecond)
	if len(done) != 2 {
		t.Fatal("Pool tasks not executed")
	}
}

func TestPoolCtx(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	pool := NewPoolCtx(1)

	err := pool.Submit(ctx, func(ctx context.Context) { time.Sleep(50 * time.Millisecond) })
	if err != nil {
		t.Fatal("PoolCtx submit failed")
	}

	// 提交超时
	ctx2, cancel2 := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel2()
	err = pool.Submit(ctx2, func(ctx context.Context) { time.Sleep(50 * time.Millisecond) })
	if err == nil {
		t.Fatal("PoolCtx expected timeout error")
	}
}

func TestRetry(t *testing.T) {
	count := 0
	res, err := Retry(3, 10*time.Millisecond, func() (int, error) {
		count++
		if count < 2 {
			return 0, errors.New("fail")
		}
		return 100, nil
	})
	if err != nil || res != 100 {
		t.Fatal("Retry failed")
	}
}

func TestRetryCtx(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	count := 0
	res, err := RetryCtx(ctx, 5, 10*time.Millisecond, func(ctx context.Context) (int, error) {
		count++
		if count < 2 {
			return 0, errors.New("fail")
		}
		return 200, nil
	})
	if err != nil || res != 200 {
		t.Fatal("RetryCtx failed")
	}

	// 测试 ctx 超时
	ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel2()
	_, err = RetryCtx(ctx2, 5, 10*time.Millisecond, func(ctx context.Context) (int, error) {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(50 * time.Millisecond):
			return 0, nil
		}
	})
	if err == nil {
		t.Fatal("RetryCtx expected timeout")
	}
}

func TestHttpAwaitAll(t *testing.T) {
	urls := []string{
		"https://httpbin.org/get",
		"https://reqres.in/api/users?page=2",
	}

	tasks := make([]func() (string, error), len(urls))
	for i, u := range urls {
		u := u
		tasks[i] = func() (string, error) {
			resp, err := http.Get(u)
			if err != nil {
				return "", err
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			return string(body), nil
		}
	}

	res, err := AwaitAll(tasks...)
	fmt.Println(res, err)
}
