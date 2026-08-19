package httpapi

import (
	"log"
	"net/http"
	"time"
)

func WithRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := time.Now()
		next.ServeHTTP(writer, request)
		log.Printf("method=%s path=%s elapsed=%s", request.Method, request.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}

func WithRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("request panic: %v", recovered)
				WriteJSON(writer, http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
			}
		}()
		next.ServeHTTP(writer, request)
	})
}

func WithMethodGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodTrace || request.Method == http.MethodConnect {
			WriteJSON(writer, http.StatusMethodNotAllowed, ErrorResponse{Error: "method is not supported"})
			return
		}
		next.ServeHTTP(writer, request)
	})
}
