package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryBasic(t *testing.T) {
	attempts := 0
	fn := func() error {
		attempts++
		if attempts < 3 {
			return errors.New("模拟错误")
		}
		return nil
	}

	err := Retry(context.Background(), fn, WithCount(3))
	if err != nil {
		t.Errorf("期望成功，但得到错误: %v", err)
	}
	if attempts != 3 {
		t.Errorf("期望3次尝试，但得到%d次", attempts)
	}
}

func TestRetryWithSpecificErrors(t *testing.T) {
	specificError := errors.New("特定错误")
	otherError := errors.New("其他错误")

	tests := []struct {
		name             string
		fn               func() error
		retryErrors      []error
		shouldSucceed    bool
		expectedAttempts int
	}{
		{
			name: "特定错误应该重试",
			fn: func() error {
				return specificError
			},
			retryErrors:      []error{specificError},
			shouldSucceed:    false,
			expectedAttempts: 4, // 3次重试 + 1次初始尝试
		},
		{
			name: "其他错误不应该重试",
			fn: func() error {
				return otherError
			},
			retryErrors:      []error{specificError},
			shouldSucceed:    false,
			expectedAttempts: 1, // 只尝试一次
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			wrappedFn := func() error {
				attempts++
				return tt.fn()
			}

			err := Retry(context.Background(), wrappedFn, WithCount(3), WithRetryErrors(tt.retryErrors...))

			if tt.shouldSucceed && err != nil {
				t.Errorf("期望成功，但得到错误: %v", err)
			}
			if !tt.shouldSucceed && err == nil {
				t.Errorf("期望失败，但得到成功")
			}
			if attempts != tt.expectedAttempts {
				t.Errorf("期望%d次尝试，但得到%d次", tt.expectedAttempts, attempts)
			}
		})
	}
}

func TestRetryWithResult(t *testing.T) {
	attempts := 0
	fn := func() (string, error) {
		attempts++
		if attempts < 3 {
			return "", errors.New("模拟错误")
		}
		return "成功", nil
	}

	result, err := RetryWithResult(context.Background(), fn, WithCount(3))
	if err != nil {
		t.Errorf("期望成功，但得到错误: %v", err)
	}
	if result != "成功" {
		t.Errorf("期望结果'成功'，但得到'%s'", result)
	}
	if attempts != 3 {
		t.Errorf("期望3次尝试，但得到%d次", attempts)
	}
}

func TestRetryWithCallbacks(t *testing.T) {
	retryCount := 0
	finalErrorCalled := false

	fn := func() error {
		return errors.New("总是失败")
	}

	err := Retry(context.Background(), fn,
		WithCount(2),
		WithOnRetry(func(attempt int, err error) {
			retryCount++
		}),
		WithOnFinalError(func(err error) {
			finalErrorCalled = true
		}),
		WithBackoff(true),
	)

	if err == nil {
		t.Error("期望失败，但得到成功")
	}
	if retryCount != 2 {
		t.Errorf("期望2次重试回调，但得到%d次", retryCount)
	}
	if !finalErrorCalled {
		t.Error("期望最终错误回调被调用")
	}
}

func TestRetryWithBackoff(t *testing.T) {
	start := time.Now()

	err := Retry(context.Background(), func() error {
		return errors.New("总是失败")
	}, WithCount(2), WithDelay(100*time.Millisecond), WithBackoff(true))

	if err == nil {
		t.Error("期望失败，但得到成功")
	}

	elapsed := time.Since(start)
	// 期望至少延迟 100ms + 200ms = 300ms
	if elapsed < 300*time.Millisecond {
		t.Errorf("期望至少300ms延迟，但只用了%v", elapsed)
	}
}

func TestRetryWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := Retry(ctx, func() error {
		time.Sleep(200 * time.Millisecond) // 模拟长时间操作
		return errors.New("模拟错误")
	}, WithCount(5))

	if err != context.DeadlineExceeded {
		t.Errorf("期望上下文超时错误，但得到: %v", err)
	}
}

func TestRetryableError(t *testing.T) {
	originalErr := errors.New("原始错误")
	retryableErr := NewRetryableError(originalErr)

	if retryableErr.Error() != "retryable error: 原始错误" {
		t.Errorf("期望错误消息'retryable error: 原始错误'，但得到'%s'", retryableErr.Error())
	}

	// 测试 Unwrap
	if errors.Unwrap(retryableErr) != originalErr {
		t.Error("Unwrap 应该返回原始错误")
	}
}
