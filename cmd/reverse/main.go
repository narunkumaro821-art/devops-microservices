package main

import (
	"log"
	"net/http"
	"os"

	"example.com/devops-microservices/internal/service"
)

func main() {
	upstreamURL := os.Getenv("UPSTREAM_URL")

	if upstreamURL == "" {
		upstreamURL = "https://hello.microservices.svc.cluster.local"
	}

	caFile := os.Getenv("CA_FILE")

	if caFile == "" {
		caFile = "/trust/ca.crt"
	}

	upstream := service.HTTPSUpstream{
		URL:    upstreamURL,
		CAFile: caFile,
	}

	handler := service.MirrorHeader(
		service.MirrorHandler(upstream),
	)

	err := service.RunTLS(
		":8417",
		"/tls/tls.crt",
		"/tls/tls.key",
		handler,
	)

	if err != nil && err != http.ErrServerClosed {
		log.Fatalf("Reverse server failed: %v", err)
	}
}
