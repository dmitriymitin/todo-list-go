package core_http_server

import "net/http"

type Route struct {
	Pattern string
	Handler http.HandlerFunc
}

func NewRoute(pattern string, handler http.HandlerFunc) *Route {
	return &Route{
		Pattern: pattern,
		Handler: handler,
	}
}
