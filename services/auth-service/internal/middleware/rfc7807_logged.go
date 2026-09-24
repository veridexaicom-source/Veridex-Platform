package middleware

import (
	"log/slog"
	"net/http"
)

// WriteProblemLogged writes a problem response with a fixed, public detail
// and logs the real error server-side. Use it on unauthenticated and
// machine-facing paths, where err.Error() can tell a caller which check a
// forged token failed, or carry database/driver text.
func WriteProblemLogged(w http.ResponseWriter, r *http.Request, status int, title, publicDetail string, err error) {
	slog.Info("request rejected", "title", title, "status", status, "path", r.URL.Path, "error", err)
	WriteRFC7807(w, status, title, publicDetail)
}
