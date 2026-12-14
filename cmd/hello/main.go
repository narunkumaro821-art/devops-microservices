package main

import (
	"log"
	"os"

	"example.com/devops-microservices/internal/service"
)

func main() {
	message := os.Getenv("MESSAGE")

	if message == "" {
		message = "Hello world"
	}

	handler := service.HelloHandler(message)

	err := service.RunTLS(
		":8443",
		"/tls/tls.crt",
		"/tls/tls.key",
		handler,
	)

	if err != nil {
		log.Fatalf("Hello server failed: %v", err)
	}
}
