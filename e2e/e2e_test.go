//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"order-packs/internal/api"
)

// newTestServer creates a test server with the given pack sizes.
// Server is auto-closed via t.Cleanup.
func newTestServer(t *testing.T, packSizes []int) (*httptest.Server, *http.Client) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.Recovery())
	handler := api.NewHandler(packSizes)
	handler.RegisterRoutes(r)
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts, ts.Client()
}

func TestE2E_CalculateEndpoint(t *testing.T) {
	t.Parallel()
	ts, client := newTestServer(t, []int{250, 500, 1000, 2000, 5000})

	tests := []struct {
		name           string
		items          int
		wantStatus     int
		wantTotalItems int
		wantTotalPacks int
		wantOversupply int
	}{
		{"1 item", 1, http.StatusOK, 250, 1, 249},
		{"251 items", 251, http.StatusOK, 500, 1, 249},
		{"12001 items", 12001, http.StatusOK, 12250, 4, 249},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(map[string]int{"items": tt.items})
			req, _ := http.NewRequest("POST", ts.URL+"/api/calculate", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}

			var result struct {
				TotalItems int `json:"total_items"`
				TotalPacks int `json:"total_packs"`
				Oversupply int `json:"oversupply"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatalf("decode failed: %v", err)
			}

			if result.TotalItems != tt.wantTotalItems {
				t.Errorf("total_items = %d, want %d", result.TotalItems, tt.wantTotalItems)
			}
			if result.TotalPacks != tt.wantTotalPacks {
				t.Errorf("total_packs = %d, want %d", result.TotalPacks, tt.wantTotalPacks)
			}
			if result.Oversupply != tt.wantOversupply {
				t.Errorf("oversupply = %d, want %d", result.Oversupply, tt.wantOversupply)
			}
		})
	}
}

func TestE2E_GetPackSizes(t *testing.T) {
	t.Parallel()
	packSizes := []int{250, 500, 1000, 2000, 5000}
	ts, client := newTestServer(t, packSizes)

	resp, err := client.Get(ts.URL + "/api/pack-sizes")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var result struct {
		PackSizes []int `json:"pack_sizes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode failed: %v", err)
	}

	if len(result.PackSizes) != len(packSizes) {
		t.Errorf("pack_sizes count = %d, want %d", len(result.PackSizes), len(packSizes))
	}
	for i, size := range packSizes {
		if result.PackSizes[i] != size {
			t.Errorf("pack_sizes[%d] = %d, want %d", i, result.PackSizes[i], size)
		}
	}
}

func TestE2E_InvalidRequest(t *testing.T) {
	t.Parallel()
	ts, client := newTestServer(t, []int{250, 500})

	tests := []struct {
		name       string
		body       []byte
		wantStatus int
	}{
		{"zero items", []byte(`{"items": 0}`), http.StatusBadRequest},
		{"invalid json", []byte(`not json`), http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("POST", ts.URL+"/api/calculate", bytes.NewBuffer(tt.body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}

			var result struct {
				Error string `json:"error"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatalf("decode failed: %v", err)
			}

			if result.Error == "" {
				t.Error("expected error message, got empty")
			}
		})
	}
}
