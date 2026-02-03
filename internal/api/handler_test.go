package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupRouter(packSizes []int) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handler := NewHandler(packSizes)
	handler.RegisterRoutes(r)
	return r
}

func TestCalculate_Success(t *testing.T) {
	router := setupRouter([]int{250, 500, 1000, 2000, 5000})

	body := []byte(`{"items": 251}`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.TotalItems != 500 {
		t.Errorf("TotalItems = %d, want 500", resp.TotalItems)
	}
	if resp.TotalPacks != 1 {
		t.Errorf("TotalPacks = %d, want 1", resp.TotalPacks)
	}
	if len(resp.Packs) != 1 {
		t.Errorf("Packs count = %d, want 1", len(resp.Packs))
	}
	if resp.Packs[0].Size != 500 || resp.Packs[0].Count != 1 {
		t.Errorf("Packs[0] = {%d, %d}, want {500, 1}", resp.Packs[0].Size, resp.Packs[0].Count)
	}
}

func TestCalculate_InvalidItems(t *testing.T) {
	router := setupRouter([]int{250, 500})

	body := []byte(`{"items": 0}`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Error == "" {
		t.Error("expected error message, got empty")
	}
}

func TestCalculate_InvalidBody(t *testing.T) {
	router := setupRouter([]int{250, 500})

	body := []byte(`not json`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCalculate_EdgeCase500k(t *testing.T) {
	router := setupRouter([]int{23, 31, 53})

	body := []byte(`{"items": 500000}`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.TotalItems != 500000 {
		t.Errorf("TotalItems = %d, want 500000", resp.TotalItems)
	}
	if resp.Oversupply != 0 {
		t.Errorf("Oversupply = %d, want 0", resp.Oversupply)
	}
}

func TestGetPackSizes(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	router := setupRouter(packSizes)

	req, _ := http.NewRequest("GET", "/api/pack-sizes", nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp PackSizesResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if len(resp.PackSizes) != len(packSizes) {
		t.Errorf("PackSizes count = %d, want %d", len(resp.PackSizes), len(packSizes))
	}

	for i, size := range packSizes {
		if resp.PackSizes[i] != size {
			t.Errorf("PackSizes[%d] = %d, want %d", i, resp.PackSizes[i], size)
		}
	}
}

func TestCalculate_ResponseFormat(t *testing.T) {
	router := setupRouter([]int{250, 500, 1000, 2000, 5000})

	body := []byte(`{"items": 12001}`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp CalculateResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	// Verify packs are sorted descending by size
	for i := 1; i < len(resp.Packs); i++ {
		if resp.Packs[i-1].Size < resp.Packs[i].Size {
			t.Errorf("Packs not sorted descending: %d < %d", resp.Packs[i-1].Size, resp.Packs[i].Size)
		}
	}

	// Verify expected packs: 5000x2, 2000x1, 250x1
	expectedPacks := map[int]int{5000: 2, 2000: 1, 250: 1}
	if len(resp.Packs) != len(expectedPacks) {
		t.Errorf("Packs count = %d, want %d", len(resp.Packs), len(expectedPacks))
	}
	for _, pack := range resp.Packs {
		want, ok := expectedPacks[pack.Size]
		if !ok {
			t.Errorf("unexpected pack size %d", pack.Size)
			continue
		}
		if want != pack.Count {
			t.Errorf("Packs[%d] = %d, want %d", pack.Size, pack.Count, want)
		}
	}
}

func TestNewHandler_DefensiveCopy(t *testing.T) {
	original := []int{250, 500, 1000}
	handler := NewHandler(original)

	// Modify original slice
	original[0] = 999

	// Handler should not be affected
	if handler.packSizes[0] == 999 {
		t.Error("Handler packSizes was modified by external change - defensive copy not working")
	}
}

func TestCalculate_MissingItems(t *testing.T) {
	router := setupRouter([]int{250, 500})

	// Empty JSON object - items field is missing
	body := []byte(`{}`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Error == "" {
		t.Error("expected error message, got empty")
	}
}

func TestCalculate_MissingContentType(t *testing.T) {
	router := setupRouter([]int{250, 500})

	body := []byte(`{"items": 251}`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	// Intentionally not setting Content-Type header

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Gin still parses JSON without Content-Type, but this documents the behavior
	// If you want to enforce Content-Type, add middleware
	if w.Code != http.StatusOK && w.Code != http.StatusBadRequest {
		t.Errorf("expected status 200 or 400, got %d", w.Code)
	}
}

func TestCalculate_ExceedsMaxItems(t *testing.T) {
	router := setupRouter([]int{250, 500, 1000})

	// 1,000,001 exceeds the max of 1,000,000
	body := []byte(`{"items": 1000001}`)
	req, _ := http.NewRequest("POST", "/api/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Error == "" {
		t.Error("expected error message, got empty")
	}
}
