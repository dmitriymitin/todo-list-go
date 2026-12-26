package core_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_middleware "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/middleware"
	"go.uber.org/zap"
)

type HTTPServer struct {
	config      Config
	mux         *http.ServeMux
	log         *core_logger.Logger
	middlewares []core_http_middleware.Middleware
}

func New(config Config, log *core_logger.Logger, middlewares []core_http_middleware.Middleware) *HTTPServer {
	return &HTTPServer{
		config:      config,
		mux:         http.NewServeMux(),
		log:         log,
		middlewares: middlewares,
	}
}

func (s *HTTPServer) RegisterRouter(routers ...*Router) {
	for _, router := range routers {
		prefix := "/api/" + string(router.apiVersion)

		s.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router),
		)
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	mux := core_http_middleware.ChainMiddlewares(s.mux, s.middlewares...)

	server := &http.Server{
		Addr:    s.config.Addr,
		Handler: mux,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		s.log.Warn("start HTTP server", zap.String("addr", s.config.Addr))

		err := server.ListenAndServe()

		// http.ErrServerClosed - возвращается, если http сервер завершился корректно
		if !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and server HTTP: %w", err)
		}
	case <-ctx.Done():
		s.log.Warn("shutdown HTTP server", zap.String("addr", s.config.Addr))

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			s.config.ShutdownTimeout,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()

			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
	}

	s.log.Warn("stopped HTTP server")
	return nil
}
