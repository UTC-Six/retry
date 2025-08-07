package retry

import (
	"context"
	"fmt"
	"time"
)

// RetryConfig 重试配置
type RetryConfig struct {
	// 重试次数，默认3次
	Count int
	// 重试间隔，默认100ms
	Delay time.Duration
	// 指定需要重试的错误类型，如果为空则所有错误都重试
	RetryErrors []error
	// 最终错误处理函数
	OnFinalError func(error)
	// 每次重试前的回调函数
	OnRetry func(attempt int, err error)
	// 是否启用指数退避
	EnableBackoff bool
	// 最大重试间隔
	MaxDelay time.Duration
}

// Option 配置选项函数
type Option func(*RetryConfig)

// WithCount 设置重试次数
func WithCount(count int) Option {
	return func(c *RetryConfig) {
		c.Count = count
	}
}

// WithDelay 设置重试间隔
func WithDelay(delay time.Duration) Option {
	return func(c *RetryConfig) {
		c.Delay = delay
	}
}

// WithRetryErrors 设置指定需要重试的错误类型
func WithRetryErrors(errors ...error) Option {
	return func(c *RetryConfig) {
		c.RetryErrors = errors
	}
}

// WithOnFinalError 设置最终错误处理函数
func WithOnFinalError(handler func(error)) Option {
	return func(c *RetryConfig) {
		c.OnFinalError = handler
	}
}

// WithOnRetry 设置每次重试前的回调函数
func WithOnRetry(handler func(attempt int, err error)) Option {
	return func(c *RetryConfig) {
		c.OnRetry = handler
	}
}

// WithBackoff 启用指数退避
func WithBackoff(enable bool) Option {
	return func(c *RetryConfig) {
		c.EnableBackoff = enable
	}
}

// WithMaxDelay 设置最大重试间隔
func WithMaxDelay(maxDelay time.Duration) Option {
	return func(c *RetryConfig) {
		c.MaxDelay = maxDelay
	}
}

// Retry 执行重试逻辑
func Retry(ctx context.Context, fn func() error, opts ...Option) error {
	config := &RetryConfig{
		Count:    3,
		Delay:    100 * time.Millisecond,
		MaxDelay: 30 * time.Second,
	}

	// 应用配置选项
	for _, opt := range opts {
		opt(config)
	}

	var lastErr error
	for attempt := 0; attempt <= config.Count; attempt++ {
		// 检查上下文是否已取消
		if ctx != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
		}

		// 执行函数
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// 检查是否需要重试
		if !shouldRetry(err, config.RetryErrors) {
			return err
		}

		// 如果是最后一次尝试，不重试
		if attempt == config.Count {
			break
		}

		// 调用重试回调
		if config.OnRetry != nil {
			config.OnRetry(attempt+1, err)
		}

		// 计算延迟时间
		delay := config.Delay
		if config.EnableBackoff {
			backoffMultiplier := 1 << uint(attempt)
			delay = time.Duration(int64(delay) * int64(backoffMultiplier))
			if delay > config.MaxDelay {
				delay = config.MaxDelay
			}
		}

		// 等待
		if ctx != nil {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		} else {
			time.Sleep(delay)
		}
	}

	// 调用最终错误处理函数
	if config.OnFinalError != nil {
		config.OnFinalError(lastErr)
	}

	return lastErr
}

// RetryWithResult 执行重试逻辑并返回结果
func RetryWithResult[T any](ctx context.Context, fn func() (T, error), opts ...Option) (T, error) {
	var result T
	err := Retry(ctx, func() error {
		var err error
		result, err = fn()
		return err
	}, opts...)
	return result, err
}

// shouldRetry 判断是否应该重试
func shouldRetry(err error, retryErrors []error) bool {
	if len(retryErrors) == 0 {
		// 如果没有指定错误类型，所有错误都重试
		return err != nil
	}

	// 检查错误是否在指定的重试错误列表中
	for _, retryErr := range retryErrors {
		if err == retryErr {
			return true
		}
	}

	return false
}

// RetryableError 可重试的错误类型
type RetryableError struct {
	Err error
}

func (e *RetryableError) Error() string {
	return fmt.Sprintf("retryable error: %v", e.Err)
}

func (e *RetryableError) Unwrap() error {
	return e.Err
}

// NewRetryableError 创建可重试错误
func NewRetryableError(err error) error {
	return &RetryableError{Err: err}
}
