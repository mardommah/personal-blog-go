package handlers

import "net/http"

func PostHandlers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		GetPostsApi(w, r)
	case "POST":
		CreatePostApi(w, r)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}
