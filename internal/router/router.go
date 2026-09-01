package router

import (
	"net/http"

	"my-blog/internal/handler"
)

func SetupRouter() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handler.Home)
	mux.HandleFunc("/about", handler.About)
	mux.HandleFunc("/blog", handler.Blog)

	return mux
}
