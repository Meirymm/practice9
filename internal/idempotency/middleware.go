package idempotency

import (
	"net/http"
	"net/http/httptest"
	"sync"
)

type CachedResponse struct {
	StatusCode int
	Body       []byte
	Completed  bool
}

type Store struct {
	mu   sync.Mutex
	data map[string]*CachedResponse
}

func NewStore() *Store {
	return &Store{data: make(map[string]*CachedResponse)}
}

func (s *Store) Get(key string) (*CachedResponse, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val, ok := s.data[key]
	return val, ok
}

func (s *Store) Start(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[key]; ok {
		return false
	}

	s.data[key] = &CachedResponse{}
	return true
}

func (s *Store) Finish(key string, code int, body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = &CachedResponse{
		StatusCode: code,
		Body:       body,
		Completed:  true,
	}
}

func Middleware(store *Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			http.Error(w, "Missing key", 400)
			return
		}

		if val, ok := store.Get(key); ok {
			if val.Completed {
				w.WriteHeader(val.StatusCode)
				w.Write(val.Body)
			} else {
				http.Error(w, "Processing", 409)
			}
			return
		}

		if !store.Start(key) {
			http.Error(w, "Conflict", 409)
			return
		}

		rec := httptest.NewRecorder()
		next.ServeHTTP(rec, r)

		store.Finish(key, rec.Code, rec.Body.Bytes())

		w.WriteHeader(rec.Code)
		w.Write(rec.Body.Bytes())
	})
}