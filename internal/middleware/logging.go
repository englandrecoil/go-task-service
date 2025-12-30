package middleware

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

type loggingResponseWriter struct {
	http.ResponseWriter
	code   int
	length int
}

func (lrw *loggingResponseWriter) WriteHeader(statusCode int) {
	lrw.code = statusCode
	lrw.ResponseWriter.WriteHeader(statusCode)
}

func (lrw *loggingResponseWriter) Write(p []byte) (int, error) {
	n, err := lrw.ResponseWriter.Write(p)
	lrw.length += n
	return n, err
}

func Logging(next http.Handler) http.Handler {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lrw := &loggingResponseWriter{ResponseWriter: w, code: http.StatusOK, length: 0}

		next.ServeHTTP(lrw, r)

		elapsed := time.Since(start)
		logger.Info("http request",
			slog.Int("status", lrw.code),
			slog.Duration("duration", elapsed),
			slog.String("remote_addr", r.RemoteAddr),
			slog.Int("bytes", lrw.length),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
		)
	})
}
