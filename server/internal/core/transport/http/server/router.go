package core_http_server

import (
	"net/http"
)

type ApiVersion string

var (
	ApiVersion1 = ApiVersion("v1")
	ApiVersion2 = ApiVersion("v2")
	ApiVersion3 = ApiVersion("v3")
)

type Router struct {
	*http.ServeMux
	apiVersion ApiVersion
}

func NewRouter(apiVersion ApiVersion) *Router {
	return &Router{
		ServeMux:   http.NewServeMux(),
		apiVersion: apiVersion,
	}
}

func (r *Router) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		h := route.WithMiddlewares()

		r.Handle(route.Pattern, h)
	}
}
