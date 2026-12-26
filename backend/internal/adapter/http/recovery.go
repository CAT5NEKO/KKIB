package httpadapter

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
)

func withRecovery(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				if logger != nil {
					logger.Error("panic recovered", "method", r.Method, "path", r.URL.Path, "panic", fmt.Sprint(recovered), "stack", string(debug.Stack()))
				}
				writeError(w, http.StatusInternalServerError, "internal_error", "処理に失敗しました", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
