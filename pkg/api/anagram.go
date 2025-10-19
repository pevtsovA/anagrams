//go:generate mockgen -source=anagram.go -destination=../../mocks/pkg/api/anagram.go -package=mocks
package api

import (
	"anagrams/internal/model"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	log "github.com/sirupsen/logrus"
)

type Service struct {
	service AnagramsResourse
}

type AnagramsResourse interface {
	GetAnagramTask(id string) (*model.AnagramTask, error)
	StartTask(words []string, caseSensitive bool) (*model.AnagramTask, error)
	ParseFile(file multipart.File, header *multipart.FileHeader) ([]string, error)
	Stats() (total int)
	ClearCache()
}

func NewService(service AnagramsResourse) *Service {
	return &Service{service: service}
}

// Health - проверка состояния сервиса
func (s *Service) Health(w http.ResponseWriter, r *http.Request) {
	render.Status(r, http.StatusOK)
	_ = render.Render(w, r, &ResponsePayload{Result: "successful"})
}

// Stats - статистика обработанных запросов
func (s *Service) Stats(w http.ResponseWriter, r *http.Request) {
	stats := "number of successful requests: " + strconv.Itoa(s.service.Stats())

	render.Status(r, http.StatusOK)
	_ = render.Render(w, r, &ResponsePayload{Result: stats})
}

// ClearCache - очистка кэша
func (s *Service) ClearCache(w http.ResponseWriter, r *http.Request) {
	s.service.ClearCache()

	render.Status(r, http.StatusOK)
	_ = render.Render(w, r, &ResponsePayload{Result: "successful"})
}

// Group - получение результата по ID задачи
func (s *Service) Group(w http.ResponseWriter, r *http.Request) {
	var err error
	defer func() {
		if err != nil {
			log.Errorln(err)
		}
	}()

	id := chi.URLParam(r, "id")

	if id == "" {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("missing id param")
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	group, err := s.service.GetAnagramTask(id)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("group with id = '%s' not found", id)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	render.Status(r, http.StatusOK)
	_ = render.Render(w, r, &ResponsePayload{Result: group})
}

// GroupAnagrams - группировка массива слов
func (s *Service) GroupAnagrams(w http.ResponseWriter, r *http.Request) {
	var err error
	defer func() {
		if err != nil {
			log.Errorln(err)
		}
	}()

	var req model.AnagramsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("invalid request body: %w", err)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	if len(req.Words) == 0 {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("words array is empty")
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	groupAnagrams, err := s.service.StartTask(req.Words, req.CaseSensitive)
	if err != nil {
		render.Status(r, http.StatusServiceUnavailable)
		err = fmt.Errorf("get group anagrams: %w", err)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	render.Status(r, http.StatusAccepted)
	_ = render.Render(w, r, &ResponsePayload{Result: groupAnagrams})
}

// UploadFile - загрузка файла со словами
func (s *Service) UploadFile(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20) // max 10MB
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("invalid multipart form: %w", err)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("file is required: %w", err)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}
	defer file.Close()

	caseSensitiveStr := r.FormValue("case_sensitive")
	caseSensitive := false
	if caseSensitiveStr != "" {
		lower := strings.ToLower(caseSensitiveStr)
		caseSensitive = (lower == "true" || lower == "1")
	}

	words, err := s.service.ParseFile(file, header)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("failed to parse file: %w", err)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}
	if len(words) == 0 {
		render.Status(r, http.StatusBadRequest)
		err = fmt.Errorf("no words found in file: %w", err)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	groupAnagrams, err := s.service.StartTask(words, caseSensitive)
	if err != nil {
		render.Status(r, http.StatusServiceUnavailable)
		err = fmt.Errorf("get group anagrams: %w", err)
		_ = render.Render(w, r, &ResponsePayload{Errors: []string{err.Error()}})
		return
	}

	render.Status(r, http.StatusAccepted)
	_ = render.Render(w, r, &ResponsePayload{Result: groupAnagrams})
}
