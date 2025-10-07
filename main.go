package main

import (
	"github.com/mardommah/go-personal-blog/config"
	"github.com/mardommah/go-personal-blog/routes"
)

func main() {
	mux := routes.RegisterRoutes()
	config.ServerConfig(mux)
}
