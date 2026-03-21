package main

import (
	"fmt"
	"helloworld/handlers"
	"log"
	"net/http"
	"os"
)

var (
	Version        = "dev"
	BuildTime      = "unknown"
	AppName        = "helloworld"
	AppDescription = "CapOS Hello World"
)

func appPort() string {
	if port := os.Getenv("PORT"); port != "" {
		return port
	}
	return "80"
}

func main() {
	port := appPort()
	router := handlers.SetupRoutes(AppName, Version, BuildTime)

	fmt.Printf("%s (%s) listening on http://0.0.0.0:%s\n", AppName, Version, port)
	fmt.Printf("Build time: %s\n", BuildTime)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal("server start failed: ", err)
	}
}
