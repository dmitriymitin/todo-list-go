package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_server "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/server"
	users_transport_http "github.com/dmitriymitin/todo-list-go/internal/features/users/transport/http"
	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.New(core_logger.MustNewConfig())
	if err != nil {
		fmt.Println("failed to init application logger: ", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("Starting ToDo application!")

	usersTransportHTTP := users_transport_http.NewUsersHTTPHandler(nil)
	userRoutes := usersTransportHTTP.Routes()

	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(userRoutes...)

	httpServer := core_http_server.New(
		core_http_server.MustNewConfig(),
		logger,
	)

	httpServer.RegisterAPIRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP Server run error", zap.Error(err))
	}
}
