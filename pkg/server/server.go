package server

import (
	"context"
	"net/http"
)

type HTTPServer struct {
	server *http.Server
}

func NewHTTPServer(handler http.Handler, addr string) *HTTPServer {
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	return &HTTPServer{server: server}
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
