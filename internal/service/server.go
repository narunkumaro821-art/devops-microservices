package service

import (
	"crypto/tls"
	"net/http"
)

func RunTLS(addr, certFile, keyFile string, handler http.Handler) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * 1e9,
		MaxHeaderBytes:    16 * 1024,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			GetCertificate: func(
				clientHello *tls.ClientHelloInfo,
			) (*tls.Certificate, error) {
				cert, err := tls.LoadX509KeyPair(certFile, keyFile)
				if err != nil {
					return nil, err
				}

				return &cert, nil
			},
		},
	}

	return server.ListenAndServeTLS("", "")
}
