package api

import (
	"sort"

	"order-packs/internal/packer"
)

// CalculateRequest represents the input for pack calculation.
type CalculateRequest struct {
	Items int `json:"items" binding:"required,min=1,max=1000000"`
}

// PackItem represents a single pack size and its count.
type PackItem struct {
	Size  int `json:"size"`
	Count int `json:"count"`
}

// CalculateResponse represents the API response for pack calculation.
type CalculateResponse struct {
	Packs      []PackItem `json:"packs"`
	TotalItems int        `json:"total_items"`
	TotalPacks int        `json:"total_packs"`
	Oversupply int        `json:"oversupply"`
}

// PackSizesResponse represents the API response for getting pack sizes.
type PackSizesResponse struct {
	PackSizes []int `json:"pack_sizes"`
}

// ErrorResponse represents an API error response.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ToResponse converts a domain Result to an API response.
// Packs are sorted descending by size for consistent output.
func ToResponse(r packer.Result) CalculateResponse {
	packs := make([]PackItem, 0, len(r.Packs))
	for size, count := range r.Packs {
		packs = append(packs, PackItem{Size: size, Count: count})
	}

	// Sort descending by size for consistent, UI-friendly output
	sort.Slice(packs, func(i, j int) bool {
		return packs[i].Size > packs[j].Size
	})

	return CalculateResponse{
		Packs:      packs,
		TotalItems: r.TotalItems,
		TotalPacks: r.TotalPacks,
		Oversupply: r.Oversupply,
	}
}
