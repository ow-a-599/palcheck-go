package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleCheck(t *testing.T) {
	mux := newMux()
	body := bytes.NewBufferString(`{"text":"A man, a plan, a canal: Panama"}`)
	req := httptest.NewRequest(http.MethodPost, "/check", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var got checkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.Palindrome {
		t.Fatalf("expected palindrome response")
	}
	if got.Normalized != "amanaplanacanalpanama" {
		t.Fatalf("normalized = %q", got.Normalized)
	}
}

func TestHandleCheckMethod(t *testing.T) {
	mux := newMux()
	req := httptest.NewRequest(http.MethodGet, "/check", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestHandleCheckBadJSON(t *testing.T) {
	mux := newMux()
	req := httptest.NewRequest(http.MethodPost, "/check", bytes.NewBufferString(`{"text":`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestRun(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run([]string{"a-man-a-plan"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run exit = %d, stderr = %q", code, errOut.String())
	}
	if out.String() != "amanaplan\tfalse\n" {
		t.Fatalf("output = %q", out.String())
	}
}
