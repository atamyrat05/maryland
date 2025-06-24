package server

import (
	"context"
	"net/http"
)

type Server struct {
	Server *http.Server
}

func (s *Server) Run(add string, handler http.Handler) error {
	s.Server = &http.Server{
		Addr:           ":" + add,
		Handler:        handler,
		MaxHeaderBytes: 1 << 22,
		ReadTimeout:    0,
		WriteTimeout:   0,
	}
	return s.Server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.Server.Shutdown(ctx)
}
