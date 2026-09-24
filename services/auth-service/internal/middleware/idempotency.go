package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"sync"
)

type IdempotencyStore interface {
	Get(key string) ([]byte, bool, error)
	Set(key string, value []byte, ttlSeconds int) error
}

type idempotencyResponseWriter struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
	mu         sync.Mutex
	store      IdempotencyStore
	key        string
	written    bool
}

func (w *idempotencyResponseWriter) WriteHeader(code int) {
	w.mu.Lock()
	if !w.written {
		w.statusCode = code
		w.written = true
	}
	w.mu.Unlock()
	w.ResponseWriter.WriteHeader(code)
}

func (w *idempotencyResponseWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	w.body.Write(b)
	w.mu.Unlock()
	return w.ResponseWriter.Write(b)
}

func IdempotencyKey(store IdempotencyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodDelete {
				next.ServeHTTP(w, r)
				return
			}

			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}

			cached, found, err := store.Get(key)
			if err == nil && found {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Idempotency-Replayed", "true")
				w.Write(cached)
				return
			}

			iw := &idempotencyResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
				store:          store,
				key:            key,
			}

			next.ServeHTTP(iw, r)

			if iw.statusCode >= 200 && iw.statusCode < 500 {
				data, _ := json.Marshal(map[string]interface{}{
					"status_code": iw.statusCode,
					"body":        iw.body.String(),
				})
				store.Set(key, data, 86400)
			}
		})
	}
}
