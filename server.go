package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

type checkRequest struct {
	Text string `json:"text"`
}

type checkResponse struct {
	Input      string `json:"input"`
	Normalized string `json:"normalized"`
	Palindrome bool   `json:"palindrome"`
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/check", handleCheck)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	return mux
}

func serve(addr string) error {
	if addr == "" {
		return errors.New("empty listen address")
	}
	return http.ListenAndServe(addr, newMux())
}

func handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req checkRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	result := Check(req.Text)
	resp := checkResponse{
		Input:      result.Input,
		Normalized: result.Normalized,
		Palindrome: result.Palindrome,
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "encoding response failed", http.StatusInternalServerError)
	}
}
