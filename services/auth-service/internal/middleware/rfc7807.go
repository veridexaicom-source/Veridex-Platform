package middleware

import (
	"encoding/json"
	"net/http"
	"runtime/debug"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/model"
)

func ErrorFormatter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				debug.PrintStack()
				WriteProblem(w, http.StatusInternalServerError, "internal-error", "an unexpected error occurred")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func WriteProblem(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	resp := model.ErrorResponse{
		Type:   "https://auth.veridexeai.com/errors/" + title,
		Title:  title,
		Status: status,
		Detail: detail,
	}
	json.NewEncoder(w).Encode(resp)
}
