package config

import (
	"fmt"
	"net/http"
)

func ServerConfig(mux *http.ServeMux) {
	server := http.ListenAndServe(":8080", mux)

	if server != nil {
		fmt.Println("Server Error")
	}

}
