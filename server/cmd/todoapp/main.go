package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_postgres_pgx_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool/pgx"
	core_http_middleware "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/middleware"
	core_http_server "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/server"
	tasks_postgres_repository "github.com/dmitriymitin/todo-list-go/internal/features/tasks/repository/postgres"
	tasks_service "github.com/dmitriymitin/todo-list-go/internal/features/tasks/service"
	tasks_transport_http "github.com/dmitriymitin/todo-list-go/internal/features/tasks/transport/http"
	users_postgres_repository "github.com/dmitriymitin/todo-list-go/internal/features/users/repository/postgres"
	users_service "github.com/dmitriymitin/todo-list-go/internal/features/users/service"
	users_transport_http "github.com/dmitriymitin/todo-list-go/internal/features/users/transport/http"
	"go.uber.org/zap"
)

var (
	timeZone = time.UTC
)

func main() {
	time.Local = timeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	log, err := core_logger.New(core_logger.MustNewConfig())
	if err != nil {
		fmt.Println("failed to init application logger: ", err)
		os.Exit(1)
	}
	defer log.Close()

	log.Debug("app time zone", zap.Any("zone", timeZone))

	log.Debug("initializing postgres connection pool")
	poolPgxConfig := core_postgres_pgx_pool.MustNewConfig()
	pool, err := core_postgres_pgx_pool.NewPool(ctx, poolPgxConfig)
	if err != nil {
		log.Fatal("failed to init application connection pool: ", zap.Error(err))
	}
	defer pool.Close()

	// tasks
	log.Debug("initializing feature", zap.String("feature", "tasks"))
	tasksRepositoryPostgres := tasks_postgres_repository.New(pool)
	tasksService := tasks_service.New(tasksRepositoryPostgres)
	tasksTransportHTTP := tasks_transport_http.NewHandler(tasksService)

	// users
	log.Debug("initializing feature", zap.String("feature", "users"))
	usersRepositoryPostgres := users_postgres_repository.New(pool)
	usersService := users_service.New(usersRepositoryPostgres)
	usersTransportHTTP := users_transport_http.NewHandler(usersService)

	// server
	log.Debug("initializing HTTP server")
	httpServer := core_http_server.New(
		core_http_server.MustNewConfig(),
		log,
		[]core_http_middleware.Middleware{
			core_http_middleware.RequestID(),
			core_http_middleware.Logger(log),
			core_http_middleware.Trace(),
			core_http_middleware.Panic(),
		},
	)
	apiRouter := core_http_server.NewRouter(core_http_server.ApiVersion1)
	apiRouter.RegisterRoutes(usersTransportHTTP.Routes()...)
	apiRouter.RegisterRoutes(tasksTransportHTTP.Routes()...)
	httpServer.RegisterRouter(apiRouter)

	if err := httpServer.Run(ctx); err != nil {
		log.Error("HTTP Server run error", zap.Error(err))
		os.Exit(1)
	}
}
