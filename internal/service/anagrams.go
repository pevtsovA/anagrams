package service

import (
	"anagrams/internal/contract"
	"anagrams/internal/model"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

type AnagramsService struct {
	storage       contract.StorageService
	cache         contract.CacheService
	mu            sync.Mutex
	totalRequests int
}

func NewAnagramsService(storage contract.StorageService, cache contract.CacheService) *AnagramsService {
	return &AnagramsService{
		storage: storage,
		cache:   cache,
	}
}

// GetAnagramTask - получение задачи
func (ar *AnagramsService) GetAnagramTask(id string) (*model.AnagramTask, error) {
	if val, ok := ar.cache.Get(id); ok {
		return val, nil
	}

	task, err := ar.storage.GetTask(id)
	if err != nil {
		return nil, err
	}

	if task.Status == model.StatusCompleted {
		ar.cache.Set(id, task)
	}

	return task, nil
}

// Stats - статистика обработанных запросов
func (ar *AnagramsService) Stats() (total int) {
	ar.mu.Lock()
	defer ar.mu.Unlock()

	return ar.totalRequests
}

// ClearCache - очистка кэша
func (ar *AnagramsService) ClearCache() {
	ar.cache.Clear()
}

// StartTask - создает задачу и стартует обработку асинхронно
func (ar *AnagramsService) StartTask(words []string, caseSensitive bool) (*model.AnagramTask, error) {
	if len(words) == 0 {
		return nil, errors.New("empty words list")
	}

	task := &model.AnagramTask{
		TaskID:        uuid.NewString(),
		Status:        model.StatusPending,
		Words:         words,
		CaseSensitive: caseSensitive,
	}
	ar.storage.SaveTask(task)
	ar.cache.Set(task.TaskID, task)

	go ar.processTask(task.TaskID)

	return task, nil
}

// processTask - обработка задачи
func (ar *AnagramsService) processTask(taskID string) {
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	task, err := ar.storage.GetTask(taskID)
	if err != nil {
		log.Errorln("process task:", err)
		return
	}

	var groups map[string][]string
	done := make(chan struct{})

	go func() {
		defer close(done)
		switch {
		case len(task.Words) > 100_000:
			groups, err = ar.groupAnagramsStream(ctx, task.Words, task.CaseSensitive)
			if err != nil {
				log.Errorln("group anagrams stream:", err)
			}
		case len(task.Words) > 10_000:
			groups, err = ar.groupAnagramsPool(ctx, task.Words, task.CaseSensitive)
			if err != nil {
				log.Errorln("group anagrams pool:", err)
			}
		default:
			groups = ar.groupAnagrams(task.Words, task.CaseSensitive)
		}
	}()

	select {
	case <-ctx.Done():
		task.Status = model.StatusFailed
		ar.storage.SaveTask(task)
		ar.cache.Set(task.TaskID, task)
		log.Errorln("process task:", ctx.Err())
		return
	case <-done:
	}

	result := make([][]string, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	duration := time.Since(start).Milliseconds()

	task.Result = result
	task.Status = model.StatusCompleted
	task.ProcessingTimeMs = duration
	task.GroupsCount = len(groups)

	ar.mu.Lock()
	ar.totalRequests++
	ar.mu.Unlock()

	ar.storage.SaveTask(task)
	ar.cache.Set(taskID, task)
}

// groupAnagrams - базовый способ группировки
func (ar *AnagramsService) groupAnagrams(words []string, caseSensitive bool) map[string][]string {
	m := make(map[string][]string)

	for _, w := range words {
		key := w
		if !caseSensitive {
			key = strings.ToLower(w)
		}

		letters := strings.Split(key, "")
		sort.Strings(letters)
		sortedKey := strings.Join(letters, "")

		m[sortedKey] = append(m[sortedKey], w)
	}

	return m
}

// groupAnagramsPool - реализует группировку с пулом горутин
func (ar *AnagramsService) groupAnagramsPool(ctx context.Context, words []string, caseSensitive bool) (map[string][]string, error) {
	workerCount := 10
	chunkSize := len(words) / workerCount

	type partialResult map[string][]string

	resultChan := make(chan partialResult, workerCount)
	var wg sync.WaitGroup

	for i := range workerCount {
		startIdx := i * chunkSize
		endIdx := startIdx + chunkSize
		if i == workerCount-1 {
			endIdx = len(words)
		}
		chunk := words[startIdx:endIdx]

		wg.Add(1)
		go func(chunk []string) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			default:
				res := ar.groupAnagrams(chunk, caseSensitive)
				select {
				case resultChan <- res:
				case <-ctx.Done():
				}
			}
		}(chunk)
	}

	wg.Wait()
	close(resultChan)

	merged := make(map[string][]string)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case partial, ok := <-resultChan:
			if !ok {
				return merged, nil
			}
			for k, v := range partial {
				merged[k] = append(merged[k], v...)
			}
		}
	}
}

// groupAnagramsStream — потоковая обработка очень большого массива
func (ar *AnagramsService) groupAnagramsStream(ctx context.Context, words []string, caseSensitive bool) (map[string][]string, error) {
	partialStream := make(chan map[string][]string)
	var wg sync.WaitGroup
	const ChunkSize = 10_000
	// Запускаем обработку чанков параллельно с ограничением количества параллельных горутин
	maxWorkers := 10
	sem := make(chan struct{}, maxWorkers) // семафор для ограничения

	for i := 0; i < len(words); i += ChunkSize {
		end := min(i+ChunkSize, len(words))
		chunk := words[i:end]

		wg.Add(1)
		sem <- struct{}{}

		go func(chunk []string) {
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}

			defer func() { <-sem }()

			res := ar.groupAnagrams(chunk, caseSensitive)

			select {
			case partialStream <- res:
			case <-ctx.Done():
				return
			}
		}(chunk)
	}

	go func() {
		wg.Wait()
		close(partialStream)
	}()

	merged := make(map[string][]string)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case partial, ok := <-partialStream:
			if !ok {
				return merged, nil
			}
			for k, v := range partial {
				merged[k] = append(merged[k], v...)
			}
		}
	}
}

// ParseFile - определяет и парсит файл как CSV или JSON
func (ar *AnagramsService) ParseFile(file multipart.File, header *multipart.FileHeader) ([]string, error) {
	contentType := header.Header.Get("Content-Type")
	fileName := header.Filename
	ext := ""
	if i := strings.LastIndex(fileName, "."); i != -1 {
		ext = strings.ToLower(fileName[i+1:])
	}

	switch {
	case strings.Contains(contentType, "text/csv") || ext == "csv":
		return ar.parseCSV(file)
	case strings.Contains(contentType, "application/json") || ext == "json":
		return ar.parseJSON(file)
	default:
		words, err := ar.parseJSON(file)
		if err == nil {
			return words, nil
		}
		file.Seek(0, io.SeekStart)
		return ar.parseCSV(file)
	}
}

// parseCSV - парсит CSV
func (ar *AnagramsService) parseCSV(file multipart.File) ([]string, error) {
	r := csv.NewReader(file)
	var words []string
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		recordStr := strings.Join(record, "")
		record = strings.Split(recordStr, ";")

		for _, word := range record {
			word = strings.TrimSpace(word)
			if word != "" {
				words = append(words, word)
			}
		}
	}

	return words, nil
}

// parseJSON - парсит JSON
func (ar *AnagramsService) parseJSON(file multipart.File) ([]string, error) {
	var words []string
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&words); err != nil {
		return nil, err
	}

	return words, nil
}
