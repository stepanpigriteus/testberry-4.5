package main

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid" // популярная и надёжная библиотека для UUID
)

func main() {
	concurrency := 50  // количество одновременных горутин
	total := 344440000 // общее количество запросов

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := &http.Client{
				// Опционально: можно настроить таймауты и транспорт для лучшей производительности
				Timeout: 30 * time.Second,
			}

			requestsPerGoroutine := total / concurrency
			for j := 0; j < requestsPerGoroutine; j++ {
				// Генерируем новый UUID v4 для каждого запроса
				id := uuid.New().String()

				// Формируем JSON с UUID в поле id
				payload := []byte(fmt.Sprintf(
					`{"id":"%s","timing":"2025-12-25T15:00:00Z","descript":"load %s","status":"pending","retry":0,"created_at":"2025-12-23T12:00:00Z"}`,
					id, id,
				))

				resp, err := client.Post("http://localhost:8080/notify", "application/json", bytes.NewReader(payload))
				if err != nil {
					// Сеть или таймаут — можно логировать
					// fmt.Printf("Error: %v\n", err)
					continue
				}
				if resp.StatusCode >= 400 {
					// Ошибка приложения — тоже можно логировать
					// fmt.Printf("Bad status: %d\n", resp.StatusCode)
				}
				resp.Body.Close()
			}
		}()
	}

	wg.Wait()
	duration := time.Since(start)
	fmt.Printf("Done: %d requests in %v (%.2f RPS)\n", total, duration, float64(total)/duration.Seconds())
}
