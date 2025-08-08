package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/UTC-Six/retry"
)

// 自定义延迟策略：随机延迟
type RandomDelay struct {
	MinDelay time.Duration
	MaxDelay time.Duration
}

func (r *RandomDelay) Delay(ctx context.Context, attempt int, baseDelay time.Duration) error {
	// 使用 baseDelay 作为种子，确保可重现
	seed := int64(baseDelay) + int64(attempt)
	randomDelay := time.Duration(seed%int64(r.MaxDelay-r.MinDelay) + int64(r.MinDelay))

	select {
	case <-time.After(randomDelay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// 自定义延迟策略：线性增长
type LinearDelay struct {
	Increment time.Duration
	MaxDelay  time.Duration
}

func (l *LinearDelay) Delay(ctx context.Context, attempt int, baseDelay time.Duration) error {
	delay := baseDelay + time.Duration(attempt)*l.Increment
	if delay > l.MaxDelay {
		delay = l.MaxDelay
	}

	select {
	case <-time.After(delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func main() {
	fmt.Println("=== 延迟策略示例 ===")

	// 模拟总是失败的操作
	failingOperation := func() error {
		return fmt.Errorf("操作失败")
	}

	// 1. 固定延迟策略
	fmt.Println("\n1. 固定延迟策略")
	start := time.Now()
	err := retry.Retry(context.Background(), failingOperation,
		retry.WithCount(3),
		retry.WithDelay(100*time.Millisecond),
		retry.WithDelayStrategy(&retry.FixedDelay{}),
	)
	elapsed := time.Since(start)
	fmt.Printf("固定延迟耗时: %v\n", elapsed)

	// 2. 指数退避策略
	fmt.Println("\n2. 指数退避策略")
	start = time.Now()
	err = retry.Retry(context.Background(), failingOperation,
		retry.WithCount(3),
		retry.WithDelay(100*time.Millisecond),
		retry.WithExponentialBackoff(1*time.Second),
	)
	elapsed = time.Since(start)
	fmt.Printf("指数退避耗时: %v\n", elapsed)

	// 3. 自定义随机延迟策略
	fmt.Println("\n3. 随机延迟策略")
	start = time.Now()
	err = retry.Retry(context.Background(), failingOperation,
		retry.WithCount(3),
		retry.WithDelay(100*time.Millisecond),
		retry.WithDelayStrategy(&RandomDelay{
			MinDelay: 50 * time.Millisecond,
			MaxDelay: 200 * time.Millisecond,
		}),
	)
	elapsed = time.Since(start)
	fmt.Printf("随机延迟耗时: %v\n", elapsed)

	// 4. 自定义线性增长延迟策略
	fmt.Println("\n4. 线性增长延迟策略")
	start = time.Now()
	err = retry.Retry(context.Background(), failingOperation,
		retry.WithCount(3),
		retry.WithDelay(100*time.Millisecond),
		retry.WithDelayStrategy(&LinearDelay{
			Increment: 50 * time.Millisecond,
			MaxDelay:  500 * time.Millisecond,
		}),
	)
	elapsed = time.Since(start)
	fmt.Printf("线性增长延迟耗时: %v\n", elapsed)

	// 5. 带回调的延迟策略
	fmt.Println("\n5. 带回调的延迟策略")
	err = retry.Retry(context.Background(), failingOperation,
		retry.WithCount(3),
		retry.WithDelay(100*time.Millisecond),
		retry.WithExponentialBackoff(1*time.Second),
		retry.WithOnRetry(func(attempt int, err error) {
			log.Printf("第%d次重试，使用指数退避", attempt)
		}),
		retry.WithOnFinalError(func(err error) {
			log.Printf("所有重试都失败了: %v", err)
		}),
	)

	// 6. 无延迟策略（立即重试）
	fmt.Println("\n6. 无延迟策略（立即重试）")
	start = time.Now()
	err = retry.Retry(context.Background(), failingOperation,
		retry.WithCount(3),
		retry.WithDelay(0), // 无延迟
	)
	elapsed = time.Since(start)
	fmt.Printf("无延迟耗时: %v\n", elapsed)

	// 7. 上下文控制的延迟
	fmt.Println("\n7. 上下文控制的延迟")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	err = retry.Retry(ctx, func() error {
		time.Sleep(200 * time.Millisecond) // 模拟耗时操作
		return fmt.Errorf("操作失败")
	}, retry.WithCount(5),
		retry.WithDelay(100*time.Millisecond),
		retry.WithExponentialBackoff(1*time.Second),
	)

	if err == context.DeadlineExceeded {
		fmt.Println("上下文超时，重试被中断")
	} else {
		fmt.Printf("重试结果: %v\n", err)
	}
}
