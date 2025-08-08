package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/UTC-Six/retry"
)

// 模拟一个可能失败的业务函数
func businessFunction() error {
	// 模拟随机失败
	if rand.Intn(10) < 7 {
		return fmt.Errorf("业务函数执行失败")
	}
	return nil
}

// 模拟一个返回结果的业务函数
func businessFunctionWithResult() (string, error) {
	if rand.Intn(10) < 7 {
		return "", fmt.Errorf("业务函数执行失败")
	}
	return "执行成功", nil
}

// 自定义错误类型
var (
	NetworkError = fmt.Errorf("网络错误")
	TimeoutError = fmt.Errorf("超时错误")
)

// 模拟网络调用
func networkCall() error {
	errors := []error{NetworkError, TimeoutError}
	return errors[rand.Intn(len(errors))]
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== 基础重试示例 ===")
	// 基础重试，默认3次
	err := retry.Retry(context.Background(), businessFunction)
	if err != nil {
		fmt.Printf("基础重试失败: %v\n", err)
	} else {
		fmt.Println("基础重试成功")
	}

	fmt.Println("\n=== 自定义重试次数示例 ===")
	// 自定义重试次数为5次
	err = retry.Retry(context.Background(), businessFunction,
		retry.WithCount(5),
	)
	if err != nil {
		fmt.Printf("自定义重试次数失败: %v\n", err)
	} else {
		fmt.Println("自定义重试次数成功")
	}

	fmt.Println("\n=== 指定错误类型重试示例 ===")
	// 只对特定错误类型重试
	err = retry.Retry(context.Background(), networkCall,
		retry.WithCount(3),
		retry.WithRetryErrors(NetworkError, TimeoutError),
	)
	if err != nil {
		fmt.Printf("指定错误类型重试失败: %v\n", err)
	} else {
		fmt.Println("指定错误类型重试成功")
	}

	fmt.Println("\n=== 带结果的重试示例 ===")
	// 带结果的重试
	result, err := retry.RetryWithResult(context.Background(), businessFunctionWithResult,
		retry.WithCount(3),
	)
	if err != nil {
		fmt.Printf("带结果重试失败: %v\n", err)
	} else {
		fmt.Printf("带结果重试成功: %s\n", result)
	}

	fmt.Println("\n=== 自定义错误处理示例 ===")
	// 自定义错误处理
	err = retry.Retry(context.Background(), businessFunction,
		retry.WithCount(3),
		retry.WithOnFinalError(func(err error) {
			log.Printf("所有重试都失败了，最终错误: %v", err)
		}),
		retry.WithOnRetry(func(attempt int, err error) {
			log.Printf("第%d次重试，错误: %v", attempt, err)
		}),
	)
	if err != nil {
		fmt.Printf("自定义错误处理重试失败: %v\n", err)
	} else {
		fmt.Println("自定义错误处理重试成功")
	}

	fmt.Println("\n=== 指数退避示例 ===")
	// 使用指数退避
	err = retry.Retry(context.Background(), businessFunction,
		retry.WithCount(3),
		retry.WithDelay(100*time.Millisecond),
		retry.WithBackoff(true),
		retry.WithMaxDelay(2*time.Second),
		retry.WithOnRetry(func(attempt int, err error) {
			log.Printf("第%d次重试，使用指数退避", attempt)
		}),
	)
	if err != nil {
		fmt.Printf("指数退避重试失败: %v\n", err)
	} else {
		fmt.Println("指数退避重试成功")
	}

	fmt.Println("\n=== 上下文取消示例 ===")
	// 使用上下文控制超时
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err = retry.Retry(ctx, func() error {
		time.Sleep(500 * time.Millisecond) // 模拟长时间操作
		return fmt.Errorf("模拟错误")
	}, retry.WithCount(5))

	if err != nil {
		fmt.Printf("上下文取消重试失败: %v\n", err)
	} else {
		fmt.Println("上下文取消重试成功")
	}
}
