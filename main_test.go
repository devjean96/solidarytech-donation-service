package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	app := &App{}
	response := httptest.NewRecorder()
	app.HealthHandler(response, httptest.NewRequest(http.MethodGet, "/health", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
	var health struct {
		Status  string `json:"status"`
		Service string `json:"service"`
	}
	if err := json.NewDecoder(response.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health.Status != "ok" || health.Service != "donation-service" {
		t.Errorf("unexpected health response: %+v", health)
	}
}

func TestDonationHandlerRejectsInvalidJSON(t *testing.T) {
	app := &App{}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/donations", strings.NewReader(`{"ngo_id":`))
	app.DonationHandler(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestDonationHandlerRejectsUnsupportedMethod(t *testing.T) {
	app := &App{}
	response := httptest.NewRecorder()
	app.DonationHandler(response, httptest.NewRequest(http.MethodDelete, "/donations", nil))

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}
