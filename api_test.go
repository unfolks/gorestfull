package main

import (
	"encoding/json"
	"fmt"
	"go-rest-api/helper"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Test JSON helpers
func TestJSONHelpers(t *testing.T) {
	// Test data
	testData := map[string]string{"message": "test"}

	// Create a response recorder
	w := httptest.NewRecorder()

	// Test WriteToResponseBody
	helper.WriteToResponseBody(w, testData)

	// Check content type
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", w.Header().Get("Content-Type"))
	}

	// Check status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	// Parse response body
	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse JSON response: %v", err)
	}

	if response["message"] != "test" {
		t.Errorf("Expected message 'test', got '%s'", response["message"])
	}

	fmt.Println("✅ JSON helper functions working correctly")
}

// Test error handling
func TestErrorHandling(t *testing.T) {
	// Test that PanicIfError works
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic but didn't get one")
		}
	}()

	// This should panic
	helper.PanicIfError(fmt.Errorf("test error"))

	fmt.Println("✅ Error handling functions working correctly")
}
