package main

import (
	"fmt"

	"gowebview/server"
)

func main() {
	cfg := server.LoadConfig(server.DefaultConfigFile)
	fmt.Printf("gowebview: start, port=%d, static=%s\n", cfg.Gin.Port, cfg.Gin.StaticDir)
	server.Run(cfg.Gin.Port, cfg.Gin.StaticDir)
}
