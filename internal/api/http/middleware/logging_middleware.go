package middleware

import ( 
	stdhttp "net/http"

	"go.uber.org/zap"
)

func LoggingMiddleware(log *zap.Logger, next stdhttp.Handler) stdhttp.Handler {
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		log.Info(
			"http request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
		)

		next.ServeHTTP(w, r)
	})
}