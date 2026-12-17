// Package sr implements a small, process-local service request example.
package sr

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

var ErrInvalidRequest = errors.New("제목은 1~200자, 본문은 1자 이상 입력해 주세요.")

type Request struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Status string `json:"status"`
}

// Service keeps data only for the lifetime of this process.
type Service struct {
	mu     sync.RWMutex
	nextID uint64
	items  map[string]Request
}

func New() *Service {
	return &Service{items: make(map[string]Request)}
}

func (s *Service) Create(title, body string) (Request, error) {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if title == "" || utf8.RuneCountInString(title) > 200 || body == "" {
		return Request{}, ErrInvalidRequest
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	item := Request{ID: strconv.FormatUint(s.nextID, 10), Title: title, Body: body, Status: "등록"}
	s.items[item.ID] = item
	return item, nil
}

func (s *Service) Get(id string) (Request, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}
