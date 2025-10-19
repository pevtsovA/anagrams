package logger

import (
	"net/http"

	log "github.com/sirupsen/logrus"
)

func init() {
	log.SetFormatter(&log.JSONFormatter{})
}

// Logger - функция логирования
func Logger(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		log.Info("resource request: ", request.URL.Path)
		handler.ServeHTTP(writer, request)
	})
}
