package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// RepoResult структура данных для передачи в Python
type RepoResult struct {
	FullName        string `json:"full_name"`
	LastPushedAt    string `json:"last_pushed_at"`
	StargazersCount int    `json:"stargazers_count"`
	Success         bool   `json:"success"`
	ErrorMessage    string `json:"error_message,omitempty"`
}

// Config для HTTP клиента
const (
	HTTPTimeout = 5 * time.Second
	UserAgent   = "GitHub-Monitor-App/1.0"
	APIEndpoint = "https://api.github.com/repos/"
)

func fetchRepo(ctx context.Context, repoName string) RepoResult {
	result := RepoResult{
		FullName: repoName,
		Success:  false,
	}

	// Создаем запрос с контекстом
	req, err := http.NewRequestWithContext(ctx, "GET", APIEndpoint+repoName, nil)
	if err != nil {
		result.ErrorMessage = err.Error()
		return result
	}

	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{Timeout: HTTPTimeout}
	resp, err := client.Do(req)
	if err != nil {
		result.ErrorMessage = err.Error()
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		result.ErrorMessage = fmt.Sprintf("API Status: %d", resp.StatusCode)
		if resp.StatusCode == 403 {
			result.ErrorMessage = "Rate Limit Exceeded"
		}
		return result
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.ErrorMessage = err.Error()
		return result
	}

	// Парсим только нужные поля в мапу для гибкости, но лучше в структуру
	// Для надежности используем интерфейс, так как структура ответа большая
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		result.ErrorMessage = err.Error()
		return result
	}

	// Извлекаем поля
	if pushedAt, ok := data["pushed_at"].(string); ok {
		result.LastPushedAt = pushedAt
	}
	if stars, ok := data["stargazers_count"].(float64); ok {
		result.StargazersCount = int(stars)
	}

	result.Success = true
	return result
}

func main() {
	// Читаем список репозиториев из аргументов или файла
	// Для примера берем из аргументов командной строки
	// Если аргументов нет, читаем из config/repos.txt (упрощено для демо: только аргументы)

	if len(os.Args) < 2 {
		log.Fatal("Usage: fetcher <repo1> <repo2> ...")
	}

	repos := os.Args[1:]
	results := make(chan RepoResult, len(repos))
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Воркеры
	for _, repo := range repos {
		wg.Add(1)
		go func(r string) {
			defer wg.Done()
			res := fetchRepo(ctx, r)
			results <- res
			// Логирование процесса в stderr
			if res.Success {
				fmt.Fprintf(os.Stderr, "[OK] Fetched %s\n", r)
			} else {
				fmt.Fprintf(os.Stderr, "[ERR] Failed %s: %s\n", r, res.ErrorMessage)
			}
		}(repo)
	}

	// Закрываем канал после завершения всех горутин
	go func() {
		wg.Wait()
		close(results)
	}()

	// Сбор результатов
	var output []RepoResult
	for res := range results {
		output = append(output, res)
	}

	// Вывод JSON в stdout (для пайпа в Python)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(output); err != nil {
		log.Fatalf("Failed to encode JSON: %v", err)
	}
}
