package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/UTC-Six/retry"
)

// 模拟业务服务
type BusinessService struct {
	client *http.Client
}

// 模拟用户数据
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

// 模拟数据库操作
func (s *BusinessService) SaveUser(user User) error {
	// 模拟数据库操作可能失败
	if rand.Intn(10) < 3 {
		return fmt.Errorf("数据库连接失败")
	}
	log.Printf("用户 %s 保存成功", user.Name)
	return nil
}

// 模拟API调用
func (s *BusinessService) CallExternalAPI(url string) ([]byte, error) {
	resp, err := s.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("网络请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("服务器错误: %d", resp.StatusCode)
	}

	// 模拟响应处理
	return []byte("API响应数据"), nil
}

// 模拟文件操作
func (s *BusinessService) ProcessFile(filename string) (string, error) {
	// 模拟文件处理可能失败
	if rand.Intn(10) < 4 {
		return "", fmt.Errorf("文件处理失败")
	}
	return fmt.Sprintf("文件 %s 处理完成", filename), nil
}

// 业务场景1: 用户注册流程
func (s *BusinessService) RegisterUser(user User) error {
	log.Printf("开始注册用户: %s", user.Name)

	// 1. 保存用户到数据库（需要重试）
	err := retry.Retry(context.Background(), func() error {
		return s.SaveUser(user)
	}, retry.WithCount(3),
		retry.WithDelay(500*time.Millisecond),
		retry.WithOnRetry(func(attempt int, err error) {
			log.Printf("保存用户重试第%d次: %v", attempt, err)
		}),
		retry.WithOnFinalError(func(err error) {
			log.Printf("用户注册失败，最终错误: %v", err)
		}),
	)

	if err != nil {
		return fmt.Errorf("用户注册失败: %w", err)
	}

	// 2. 调用外部API（需要重试）
	_, err = retry.RetryWithResult(context.Background(), func() ([]byte, error) {
		return s.CallExternalAPI("https://api.example.com/register")
	}, retry.WithCount(3),
		retry.WithDelay(1*time.Second),
		retry.WithBackoff(true),
		retry.WithMaxDelay(5*time.Second),
		retry.WithOnRetry(func(attempt int, err error) {
			log.Printf("API调用重试第%d次: %v", attempt, err)
		}),
	)

	if err != nil {
		return fmt.Errorf("API调用失败: %w", err)
	}

	log.Printf("用户 %s 注册成功", user.Name)
	return nil
}

// 业务场景2: 批量文件处理
func (s *BusinessService) ProcessFiles(filenames []string) ([]string, error) {
	log.Printf("开始处理 %d 个文件", len(filenames))

	var results []string
	for _, filename := range filenames {
		result, err := retry.RetryWithResult(context.Background(), func() (string, error) {
			return s.ProcessFile(filename)
		}, retry.WithCount(2),
			retry.WithDelay(200*time.Millisecond),
			retry.WithOnRetry(func(attempt int, err error) {
				log.Printf("文件 %s 处理重试第%d次: %v", filename, attempt, err)
			}),
		)

		if err != nil {
			log.Printf("文件 %s 处理失败: %v", filename, err)
			continue
		}

		results = append(results, result)
	}

	return results, nil
}

// 业务场景3: 带超时的业务操作
func (s *BusinessService) ProcessWithTimeout() error {
	// 设置5秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return retry.Retry(ctx, func() error {
		// 模拟耗时操作
		time.Sleep(1 * time.Second)

		if rand.Intn(10) < 5 {
			return fmt.Errorf("操作失败")
		}

		return nil
	}, retry.WithCount(10),
		retry.WithDelay(500*time.Millisecond),
		retry.WithOnRetry(func(attempt int, err error) {
			log.Printf("超时操作重试第%d次: %v", attempt, err)
		}),
	)
}

func main() {
	// 初始化业务服务
	service := &BusinessService{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== 业务场景示例 ===")

	// 场景1: 用户注册
	fmt.Println("\n1. 用户注册流程")
	user := User{ID: "123", Name: "张三", Age: 25}
	err := service.RegisterUser(user)
	if err != nil {
		log.Printf("用户注册失败: %v", err)
	}

	// 场景2: 批量文件处理
	fmt.Println("\n2. 批量文件处理")
	filenames := []string{"file1.txt", "file2.txt", "file3.txt", "file4.txt"}
	results, err := service.ProcessFiles(filenames)
	if err != nil {
		log.Printf("文件处理失败: %v", err)
	} else {
		log.Printf("成功处理 %d 个文件", len(results))
		for _, result := range results {
			log.Printf("  - %s", result)
		}
	}

	// 场景3: 带超时的操作
	fmt.Println("\n3. 带超时的业务操作")
	err = service.ProcessWithTimeout()
	if err != nil {
		log.Printf("超时操作失败: %v", err)
	} else {
		log.Printf("超时操作成功")
	}
}
