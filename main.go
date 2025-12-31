package main

import (
	server "github.com/developersajadur/url-shortener/cmd"
	"github.com/developersajadur/url-shortener/internal/config"
)

func main() {
	// Initialize environment variables and DB
	config.Init()

	// Run server
	server.RunServer()
}
