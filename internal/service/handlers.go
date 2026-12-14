package service

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"
)

// Document represents the JSON response.
type Document struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

// APIError represents an API error.
type APIError struct {
	Error string `json:"error"`
}

// writeJSON sends a JSON response.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON encoding error: %v", err)
	}
}

// HelloHandler returns a dynamic Hello message.
func HelloHandler(defaultMessage string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			writeJSON(w, http.StatusOK, map[string]string{
				"status": "ok",
			})
			return
		}

		if r.URL.Path != "/" {
			writeJSON(w, http.StatusNotFound, APIError{
				Error: "not found",
			})
			return
		}

		// Read the message supplied by the client.
		message := r.URL.Query().Get("message")

		// Use the default message if no message is supplied.
		if message == "" {
			message = defaultMessage
		}

		writeJSON(w, http.StatusOK, Document{
			ID:      "1",
			Message: message,
		})
	})
}

// Reverse reverses Unicode code points.
func Reverse(input string) string {
	runes := []rune(input)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

// MirrorHandler fetches and transforms upstream data.
func MirrorHandler(upstream Upstream) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			writeJSON(w, http.StatusOK, map[string]string{
				"status": "ok",
			})
			return
		}

		if r.URL.Path != "/" {
			writeJSON(w, http.StatusNotFound, APIError{
				Error: "not found",
			})
			return
		}

		// Forward the incoming message to the upstream service.
		doc, err := upstream.Fetch(r.Context(), r.URL.Query().Get("message"))
		if err != nil {
			log.Printf("Upstream request failed: %v", err)

			writeJSON(w, http.StatusBadGateway, APIError{
				Error: "upstream service unavailable",
			})
			return
		}

		if !utf8.ValidString(doc.Message) {
			writeJSON(w, http.StatusBadGateway, APIError{
				Error: "invalid upstream UTF-8",
			})
			return
		}

		// Uppercase and reverse the upstream message.
		doc.Message = strings.ToUpper(Reverse(doc.Message))

		writeJSON(w, http.StatusOK, doc)
	})
}

// MirrorHeader adds the required response header.
func MirrorHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Mirror-Id", "k7")
		next.ServeHTTP(w, r)
	})
}
