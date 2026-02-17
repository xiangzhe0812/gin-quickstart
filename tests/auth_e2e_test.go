package main

import (
	"bytes"
	"encoding/json"
	"gin-quickstart/router"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)



func TestAuthEndpoints(t *testing.T) {
	cleanup, err := InitTestDB()
	if err != nil {
		t.Fatalf("Failed to initialize test database: %v", err)
	}
	defer cleanup()

	router := router.SetupRouter()

	// Test user registration
	t.Run("Register", func(t *testing.T) {
		payload := map[string]string{
			"username": "testuser",
			"email":    "testuser@gmail.com",
			"password": "password123",
		}
		body, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/auth/signup", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		data := response["data"].(map[string]interface{})
		assert.Equal(t, payload["username"], data["username"])
		assert.Equal(t, payload["email"], data["email"])

	})

	// Test user login
	t.Run("Login", func(t *testing.T) {
		payload := map[string]string{
			"email":    "testuser@gmail.com",
			"password": "password123",
		}
		body, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		assert.NotNil(t, response["token"], "expected a token in login response")
	})

}