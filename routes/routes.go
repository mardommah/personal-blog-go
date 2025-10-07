package routes

import (
	"net/http"

	"github.com/mardommah/go-personal-blog/handlers"
)

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.ServerHandlerHome)
	mux.HandleFunc("/posts", handlers.PostHandlers)
	mux.HandleFunc("/post/", handlers.GetPostById)

	return mux
}
