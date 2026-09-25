package middleware

import "net/http"

// MaxBody caps request bodies. Every handler decodes JSON straight from
// r.Body with no limit, so without this any caller -- including the
// unauthenticated login, reset and MFA endpoints -- could stream an
// arbitrarily large body into memory. Paths in overrides get their own cap
// (the admin bulk import accepts multipart files up to 32 MiB).
func MaxBody(limit int64, overrides map[string]int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := limit
			if o, ok := overrides[r.URL.Path]; ok {
				n = o
			}
			if r.ContentLength > n {
				WriteRFC7807(w, http.StatusRequestEntityTooLarge, "body-too-large", "request body too large")
				return
			}
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, n)
			}
			next.ServeHTTP(w, r)
		})
	}
}
