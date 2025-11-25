# async-go

# asyncx

Go Async / Await 风格工具库  
支持泛型、普通版与 Context 版，方便处理并发、超时、重试和任务组合。

## 功能列表

| 功能 | 方法 |
|------|------|
| Await 异步执行 | `Await` / `AwaitTimeout` / `AwaitCtx` / `AwaitTimeoutCtx` |
| 并行执行多个任务 | `AwaitAll` / `AwaitAllCtx` |
| 返回最先完成的任务 | `AwaitAny` / `AwaitAnyCtx` |
| Goroutine 并发池 | `Pool` / `PoolCtx` |
| 重试机制 | `Retry` / `RetryCtx` |

---

## 安装

```bash
go get github.com/fireinrain/async-go
```

## 使用示例

1. Await/AwaitTimeout 示例
```go
package main

import (
	"fmt"
	"time"
	asyncx "github.com/fireinrain/async-go"
)

func main() {
	// 普通 Await
	res, err := asyncx.Await(func() (string, error) {
		time.Sleep(time.Second)
		return "hello", nil
	})
	fmt.Println(res, err)

	// AwaitTimeout
	res2, err2 := asyncx.AwaitTimeout(500*time.Millisecond, func() (string, error) {
		time.Sleep(time.Second)
		return "world", nil
	})
	fmt.Println(res2, err2) // 超时返回
}
 

```


2. AwaitCtx / AwaitTimeoutCtx

```go
package main

import (
	"context"
	"fmt"
	"time"
	asyncx "github.com/fireinrain/async-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	res, err := asyncx.AwaitCtx(ctx, func(ctx context.Context) (string, error) {
		time.Sleep(100 * time.Millisecond)
		return "ok", nil
	})
	fmt.Println(res, err)

	// 超时测试
	res2, err2 := asyncx.AwaitTimeoutCtx(ctx, 50*time.Millisecond, func(ctx context.Context) (string, error) {
		time.Sleep(100 * time.Millisecond)
		return "fail", nil
	})
	fmt.Println(res2, err2) // ctx deadline exceeded
}

```

3. AwaitAll / AwaitAllCtx
```go
tasks := []func() (int, error){
	func() (int, error) { return 1, nil },
	func() (int, error) { return 2, nil },
}

res, err := asyncx.AwaitAll(tasks...)
fmt.Println(res, err) // [1 2]

// 带 Context 版
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()

tasksCtx := []func(context.Context) (int, error){
	func(ctx context.Context) (int, error) { return 1, nil },
	func(ctx context.Context) (int, error) { return 2, nil },
}
res2, err2 := asyncx.AwaitAllCtx(ctx, tasksCtx...)
fmt.Println(res2, err2)



```

4. AwaitAny / AwaitAnyCtx

```go
tasks := []func() (string, error){
	func() (string, error) { time.Sleep(100 * time.Millisecond); return "slow", nil },
	func() (string, error) { return "fast", nil },
}

res, err := asyncx.AwaitAny(tasks...)
fmt.Println(res, err) // "fast"

// 带 ctx
ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
defer cancel()

tasksCtx := []func(context.Context) (string, error){
	func(ctx context.Context) (string, error) { time.Sleep(100 * time.Millisecond); return "slow", nil },
	func(ctx context.Context) (string, error) { return "fast", nil },
}

res2, err2 := asyncx.AwaitAnyCtx(ctx, tasksCtx...)
fmt.Println(res2, err2) // "fast"




```

5. Goroutine Pool / PoolCtx
```go


pool := asyncx.NewPool(2)

done := make(chan string, 4)
for i := 0; i < 4; i++ {
	n := i
	pool.Submit(func() {
		time.Sleep(time.Millisecond * 50)
		done <- fmt.Sprintf("task %d done", n)
	})
}

for i := 0; i < 4; i++ {
	fmt.Println(<-done)
}

// 带 ctx
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
poolCtx := asyncx.NewPoolCtx(2)
poolCtx.Submit(ctx, func(ctx context.Context) {
	fmt.Println("ctx pool task")
})

```


6. Retry / RetryCtx
```go


count := 0
res, err := asyncx.Retry(3, time.Millisecond*10, func() (int, error) {
	count++
	if count < 2 {
		return 0, fmt.Errorf("fail")
	}
	return 100, nil
})
fmt.Println(res, err)

// 带 ctx
ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*50)
defer cancel()

count2 := 0
res2, err2 := asyncx.RetryCtx(ctx, 5, time.Millisecond*10, func(ctx context.Context) (int, error) {
	count2++
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	default:
	}
	if count2 < 2 {
		return 0, fmt.Errorf("fail")
	}
	return 200, nil
})
fmt.Println(res2, err2)

```

7. 测试 HTTP 请求示例
```go
package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	
	asyncx "github.com/fireinrain/async-go"
)

func main() {
	urls := []string{
		"https://httpbin.org/get",
		"https://httpbin.org/status/500",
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
			body, _ := ioutil.ReadAll(resp.Body)
			return string(body), nil
		}
	}

	res, err := asyncx.AwaitAll(tasks...)
	fmt.Println(res, err)
}




```

