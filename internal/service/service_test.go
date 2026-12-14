package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockUpstream struct {
	doc Document
	err error
}

func (m mockUpstream) Fetch(ctx context.Context, message string) (Document, error) {
	return m.doc, m.err
}

func TestHelloHandler(t *testing.T) {
	handler := HelloHandler("Hello world")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var doc Document

	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}

	if doc.ID != "1" || doc.Message != "Hello world" {
		t.Fatalf("unexpected response: %+v", doc)
	}
}

func TestReverse(t *testing.T) {
	input := "Hello world"
	expected := "dlrow olleH"

	actual := Reverse(input)

	if actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}

func TestReverseUnicode(t *testing.T) {
	input := "Hello 🌍"
	expected := "🌍 olleH"

	if actual := Reverse(input); actual != expected {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}

func TestMirrorHandler(t *testing.T) {
	upstream := mockUpstream{
		doc: Document{
			ID:      "1",
			Message: "Hello world",
		},
	}

	handler := MirrorHandler(upstream)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var doc Document

	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}

	if doc.ID != "1" {
		t.Fatalf("ID changed: %s", doc.ID)
	}

	if doc.Message != "DLROW OLLEH" {
		t.Fatalf("unexpected message: %s", doc.Message)
	}
}

func TestMirrorHeader(t *testing.T) {
	handler := MirrorHeader(HelloHandler("test"))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if actual := rec.Header().Get("X-Mirror-Id"); actual != "k7" {
		t.Fatalf("expected k7, got %s", actual)
	}
}

func TestMirrorUpstreamFailure(t *testing.T) {
	upstream := mockUpstream{
		err: errors.New("hello unavailable"),
	}

	handler := MirrorHeader(MirrorHandler(upstream))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}

	if rec.Header().Get("X-Mirror-Id") != "k7" {
		t.Fatal("mirror header missing")
	}
}
