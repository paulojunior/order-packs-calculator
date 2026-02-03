package packer

import (
	"errors"
	"fmt"
	"testing"
)

func TestCalculatePacks(t *testing.T) {
	packSizes := []int{250, 500, 1000, 2000, 5000}

	tests := []struct {
		name           string
		items          int
		expectedPacks  map[int]int
		expectedTotal  int
		expectedNPacks int
		oversupply     int
	}{
		{
			name:           "1 item should use smallest pack",
			items:          1,
			expectedPacks:  map[int]int{250: 1},
			expectedTotal:  250,
			expectedNPacks: 1,
			oversupply:     249,
		},
		{
			name:           "250 items exact match",
			items:          250,
			expectedPacks:  map[int]int{250: 1},
			expectedTotal:  250,
			expectedNPacks: 1,
			oversupply:     0,
		},
		{
			name:           "251 items should use 500 (fewer packs than 2x250)",
			items:          251,
			expectedPacks:  map[int]int{500: 1},
			expectedTotal:  500,
			expectedNPacks: 1,
			oversupply:     249,
		},
		{
			name:           "501 items should use 500+250",
			items:          501,
			expectedPacks:  map[int]int{500: 1, 250: 1},
			expectedTotal:  750,
			expectedNPacks: 2,
			oversupply:     249,
		},
		{
			name:           "12001 items optimal combination",
			items:          12001,
			expectedPacks:  map[int]int{5000: 2, 2000: 1, 250: 1},
			expectedTotal:  12250,
			expectedNPacks: 4,
			oversupply:     249,
		},
		{
			name:           "exact match with large order",
			items:          5000,
			expectedPacks:  map[int]int{5000: 1},
			expectedTotal:  5000,
			expectedNPacks: 1,
			oversupply:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CalculatePacks(tt.items, packSizes)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.TotalItems != tt.expectedTotal {
				t.Errorf("TotalItems = %d, want %d", result.TotalItems, tt.expectedTotal)
			}

			if result.TotalPacks != tt.expectedNPacks {
				t.Errorf("TotalPacks = %d, want %d", result.TotalPacks, tt.expectedNPacks)
			}

			if result.Oversupply != tt.oversupply {
				t.Errorf("Oversupply = %d, want %d", result.Oversupply, tt.oversupply)
			}

			if len(result.Packs) != len(tt.expectedPacks) {
				t.Errorf("Packs count = %d, want %d", len(result.Packs), len(tt.expectedPacks))
			}

			for size, count := range tt.expectedPacks {
				if result.Packs[size] != count {
					t.Errorf("Packs[%d] = %d, want %d", size, result.Packs[size], count)
				}
			}
		})
	}
}

func TestCalculatePacks_Errors(t *testing.T) {
	tests := []struct {
		name      string
		items     int
		packSizes []int
		wantErr   error
	}{
		{
			name:      "zero items returns error",
			items:     0,
			packSizes: []int{250, 500},
			wantErr:   ErrInvalidItems,
		},
		{
			name:      "negative items returns error",
			items:     -10,
			packSizes: []int{250, 500},
			wantErr:   ErrInvalidItems,
		},
		{
			name:      "empty pack sizes returns error",
			items:     100,
			packSizes: []int{},
			wantErr:   ErrNoPackSizes,
		},
		{
			name:      "nil pack sizes returns error",
			items:     100,
			packSizes: nil,
			wantErr:   ErrNoPackSizes,
		},
		{
			name:      "zero in pack sizes returns error",
			items:     100,
			packSizes: []int{250, 0, 500},
			wantErr:   ErrInvalidPackSize,
		},
		{
			name:      "negative in pack sizes returns error",
			items:     100,
			packSizes: []int{250, -100, 500},
			wantErr:   ErrInvalidPackSize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CalculatePacks(tt.items, tt.packSizes)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCalculatePacks_Normalization(t *testing.T) {
	// Duplicates should be handled
	result, err := CalculatePacks(251, []int{250, 500, 250, 500})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TotalItems != 500 {
		t.Errorf("TotalItems = %d, want 500", result.TotalItems)
	}
}

func TestCalculatePacks_MinimizesItemsOverPacks(t *testing.T) {
	// With packs [300, 500], ordering 501:
	// Option A: 2×300 = 600 items, 2 packs
	// Option B: 1×500 + 1×300 = 800 items, 2 packs
	// Should choose A (fewer items)
	packSizes := []int{300, 500}
	result, err := CalculatePacks(501, packSizes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TotalItems != 600 {
		t.Errorf("Should minimize items first: got %d, want 600", result.TotalItems)
	}
}

func TestCalculatePacks_Determinism(t *testing.T) {
	// Run multiple times to ensure consistent results including pack composition
	packSizes := []int{250, 500, 1000, 2000, 5000}
	expectedPacks := map[int]int{5000: 2, 2000: 1, 250: 1}

	for i := 0; i < 10; i++ {
		result, err := CalculatePacks(12001, packSizes)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result.TotalItems != 12250 {
			t.Errorf("Run %d: TotalItems = %d, want 12250", i, result.TotalItems)
		}
		if result.TotalPacks != 4 {
			t.Errorf("Run %d: TotalPacks = %d, want 4", i, result.TotalPacks)
		}
		if len(result.Packs) != len(expectedPacks) {
			t.Errorf("Run %d: Packs count = %d, want %d", i, len(result.Packs), len(expectedPacks))
		}
		for size, count := range expectedPacks {
			if result.Packs[size] != count {
				t.Errorf("Run %d: Packs[%d] = %d, want %d", i, size, result.Packs[size], count)
			}
		}
	}
}

// TestCalculatePacks_EdgeCase500k is the critical test that breaks greedy solutions.
// This is a must-have test case from the challenge specification.
func TestCalculatePacks_EdgeCase500k(t *testing.T) {
	packSizes := []int{23, 31, 53}
	result, err := CalculatePacks(500000, packSizes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedPacks := map[int]int{23: 2, 31: 7, 53: 9429}
	expectedTotal := 500000
	expectedNPacks := 9438

	if result.TotalItems != expectedTotal {
		t.Errorf("TotalItems = %d, want %d", result.TotalItems, expectedTotal)
	}
	if result.TotalPacks != expectedNPacks {
		t.Errorf("TotalPacks = %d, want %d", result.TotalPacks, expectedNPacks)
	}
	if result.Oversupply != 0 {
		t.Errorf("Oversupply = %d, want 0", result.Oversupply)
	}
	if len(result.Packs) != len(expectedPacks) {
		t.Errorf("Packs count = %d, want %d", len(result.Packs), len(expectedPacks))
	}
	for size, count := range expectedPacks {
		if result.Packs[size] != count {
			t.Errorf("Packs[%d] = %d, want %d", size, result.Packs[size], count)
		}
	}
}

// TestCalculatePacks_Invariants validates that result fields are consistent.
func TestCalculatePacks_Invariants(t *testing.T) {
	testCases := []struct {
		items     int
		packSizes []int
	}{
		{1, []int{250, 500, 1000, 2000, 5000}},
		{251, []int{250, 500, 1000, 2000, 5000}},
		{12001, []int{250, 500, 1000, 2000, 5000}},
		{500000, []int{23, 31, 53}},
		{501, []int{300, 500}},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("items=%d", tc.items), func(t *testing.T) {
			result, err := CalculatePacks(tc.items, tc.packSizes)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Invariant 1: TotalItems >= items
			if result.TotalItems < tc.items {
				t.Errorf("TotalItems (%d) < items", result.TotalItems)
			}

			// Invariant 2: Oversupply == TotalItems - items
			if result.Oversupply != result.TotalItems-tc.items {
				t.Errorf("Oversupply (%d) != TotalItems - items (%d)",
					result.Oversupply, result.TotalItems-tc.items)
			}

			// Invariant 3: TotalPacks == sum(count)
			sumPacks := 0
			for _, count := range result.Packs {
				sumPacks += count
			}
			if result.TotalPacks != sumPacks {
				t.Errorf("TotalPacks (%d) != sum of packs (%d)",
					result.TotalPacks, sumPacks)
			}

			// Invariant 4: TotalItems == sum(size * count)
			sumItems := 0
			for size, count := range result.Packs {
				sumItems += size * count
			}
			if result.TotalItems != sumItems {
				t.Errorf("TotalItems (%d) != sum of items (%d)",
					result.TotalItems, sumItems)
			}

			// Invariant 5: all pack sizes in result must be from input
			allowed := make(map[int]struct{})
			for _, s := range tc.packSizes {
				allowed[s] = struct{}{}
			}
			for size := range result.Packs {
				if _, ok := allowed[size]; !ok {
					t.Errorf("result contains invalid pack size %d", size)
				}
			}
		})
	}
}

// TestCalculatePacks_UnorderedInput ensures normalization sorts correctly.
func TestCalculatePacks_UnorderedInput(t *testing.T) {
	// Same pack sizes but in different order
	ordered := []int{250, 500, 1000, 2000, 5000}
	unordered := []int{5000, 250, 2000, 500, 1000}

	result1, err := CalculatePacks(12001, ordered)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result2, err := CalculatePacks(12001, unordered)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result1.TotalItems != result2.TotalItems {
		t.Errorf("TotalItems mismatch: ordered=%d, unordered=%d",
			result1.TotalItems, result2.TotalItems)
	}
	if result1.TotalPacks != result2.TotalPacks {
		t.Errorf("TotalPacks mismatch: ordered=%d, unordered=%d",
			result1.TotalPacks, result2.TotalPacks)
	}
	for size, count := range result1.Packs {
		if result2.Packs[size] != count {
			t.Errorf("Packs[%d] mismatch: ordered=%d, unordered=%d",
				size, count, result2.Packs[size])
		}
	}
}

// TestCalculatePacks_MinimizesPacksWhenTotalEquals tests rule #2 from the specification:
// when total items is the same, choose fewer packs.
func TestCalculatePacks_MinimizesPacksWhenTotalEquals(t *testing.T) {
	// packSizes: [4, 6, 8]
	// items: 11
	// Minimum total >= 11 is 12
	// Options for 12:
	//   - 6+6 = 12 (2 packs)
	//   - 4+4+4 = 12 (3 packs)
	//   - 4+8 = 12 (2 packs)
	// Either 6+6 or 4+8 is valid (both have 2 packs).
	// The solver must NOT choose 4+4+4 (3 packs).
	packSizes := []int{4, 6, 8}
	result, err := CalculatePacks(11, packSizes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TotalItems != 12 {
		t.Errorf("TotalItems = %d, want 12", result.TotalItems)
	}
	if result.TotalPacks != 2 {
		t.Errorf("TotalPacks = %d, want 2 (should minimize packs)", result.TotalPacks)
	}
	// Should not be 4+4+4
	if result.Packs[4] == 3 {
		t.Error("Should not use 4+4+4 (3 packs) when 2 packs is possible")
	}
}

// Benchmarks

func BenchmarkCalculatePacks_MediumOrder(b *testing.B) {
	packSizes := []int{250, 500, 1000, 2000, 5000}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := CalculatePacks(12001, packSizes)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
		_ = result
	}
}

func BenchmarkCalculatePacks_EdgeCase500k(b *testing.B) {
	// Critical edge case from challenge specification
	packSizes := []int{23, 31, 53}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := CalculatePacks(500000, packSizes)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
		_ = result
	}
}
