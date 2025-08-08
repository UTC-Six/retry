# retry

一个通用的重试工具包，支持灵活的重试策略和错误处理。

## 特性

- ✅ 支持任意函数的重试
- ✅ 可配置重试次数（默认3次）
- ✅ 支持指定错误类型重试
- ✅ 自定义最终错误处理函数
- ✅ 支持重试回调函数
- ✅ 支持指数退避策略
- ✅ 支持上下文控制（超时、取消）
- ✅ 支持带结果的重试
- ✅ 类型安全的泛型支持

## 安装

```bash
go get github.com/your-username/retry
```

## 快速开始

### 基础用法

```go
package main

import (
    "context"
    "fmt"
    "retry"
)

func main() {
    // 基础重试，默认3次
    err := retry.Retry(context.Background(), func() error {
        // 你的业务逻辑
        return fmt.Errorf("模拟错误")
    })
    
    if err != nil {
        fmt.Printf("重试失败: %v\n", err)
    }
}
```

### 自定义重试次数

```go
err := retry.Retry(context.Background(), businessFunction,
    retry.WithCount(5), // 重试5次
)
```

### 指定错误类型重试

```go
var (
    NetworkError = fmt.Errorf("网络错误")
    TimeoutError = fmt.Errorf("超时错误")
)

err := retry.Retry(context.Background(), networkCall,
    retry.WithCount(3),
    retry.WithRetryErrors(NetworkError, TimeoutError), // 只对特定错误重试
)
```

### 带结果的重试

```go
result, err := retry.RetryWithResult(context.Background(), func() (string, error) {
    // 返回结果和错误
    return "成功", nil
}, retry.WithCount(3))
```

### 自定义错误处理

```go
err := retry.Retry(context.Background(), businessFunction,
    retry.WithCount(3),
    retry.WithOnFinalError(func(err error) {
        // 所有重试都失败后的处理
        log.Printf("最终失败: %v", err)
    }),
    retry.WithOnRetry(func(attempt int, err error) {
        // 每次重试前的回调
        log.Printf("第%d次重试，错误: %v", attempt, err)
    }),
)
```

### 指数退避

```go
err := retry.Retry(context.Background(), businessFunction,
    retry.WithCount(3),
    retry.WithDelay(100*time.Millisecond),
    retry.WithExponentialBackoff(2*time.Second), // 指数退避策略
)
```

### 自定义延迟策略

```go
// 自定义延迟策略
type CustomDelay struct{}

func (c *CustomDelay) Delay(ctx context.Context, attempt int, baseDelay time.Duration) error {
    // 自定义延迟逻辑
    delay := baseDelay * time.Duration(attempt+1)
    select {
    case <-time.After(delay):
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

err := retry.Retry(context.Background(), businessFunction,
    retry.WithCount(3),
    retry.WithDelay(100*time.Millisecond),
    retry.WithDelayStrategy(&CustomDelay{}),
)
```

### 上下文控制

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

err := retry.Retry(ctx, businessFunction,
    retry.WithCount(10),
)
```

## API 参考

### 函数

#### `Retry(ctx context.Context, fn func() error, opts ...Option) error`

执行重试逻辑。

- `ctx`: 上下文，用于控制超时和取消
- `fn`: 要重试的函数
- `opts`: 配置选项

#### `RetryWithResult[T any](ctx context.Context, fn func() (T, error), opts ...Option) (T, error)`

执行重试逻辑并返回结果。

- `T`: 返回结果的类型
- `fn`: 要重试的函数，返回结果和错误

### 配置选项

#### `WithCount(count int) Option`

设置重试次数。

#### `WithDelay(delay time.Duration) Option`

设置重试间隔。

#### `WithRetryErrors(errors ...error) Option`

设置指定需要重试的错误类型。如果不设置，所有错误都会重试。

#### `WithOnFinalError(handler func(error)) Option`

设置最终错误处理函数。

#### `WithOnRetry(handler func(attempt int, err error)) Option`

设置每次重试前的回调函数。

#### `WithBackoff(enable bool) Option`

启用或禁用指数退避（兼容性选项）。

#### `WithExponentialBackoff(maxDelay time.Duration) Option`

设置指数退避策略。

#### `WithDelayStrategy(strategy DelayStrategy) Option`

设置自定义延迟策略。

#### `WithMaxDelay(maxDelay time.Duration) Option`

设置最大重试间隔（用于指数退避）。

### 延迟策略

#### `DelayStrategy`

延迟策略接口，用于自定义延迟逻辑。

```go
type DelayStrategy interface {
    Delay(ctx context.Context, attempt int, baseDelay time.Duration) error
}
```

#### `FixedDelay`

固定延迟策略，每次重试使用相同的延迟时间。

#### `ExponentialBackoff`

指数退避策略，延迟时间按指数增长。

### 错误类型

#### `RetryableError`

可重试的错误类型。

```go
err := retry.NewRetryableError(originalError)
```

## 使用场景

### 1. HTTP 请求重试

```go
func makeHTTPRequest() error {
    resp, err := http.Get("https://api.example.com/data")
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode >= 500 {
        return fmt.Errorf("服务器错误: %d", resp.StatusCode)
    }
    return nil
}

err := retry.Retry(context.Background(), makeHTTPRequest,
    retry.WithCount(3),
    retry.WithDelay(1*time.Second),
    retry.WithBackoff(true),
)
```

### 2. 数据库操作重试

```go
func saveToDatabase(data interface{}) error {
    // 数据库操作
    return db.Save(data)
}

err := retry.Retry(context.Background(), func() error {
    return saveToDatabase(userData)
}, retry.WithCount(5))
```

### 3. 文件操作重试

```go
func readFile(path string) ([]byte, error) {
    return os.ReadFile(path)
}

data, err := retry.RetryWithResult(context.Background(), func() ([]byte, error) {
    return readFile("/path/to/file")
}, retry.WithCount(3))
```

## 测试

运行测试：

```bash
go test -v
```

## 许可证

MIT License
