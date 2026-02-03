package packer

import (
	"errors"
	"sort"
)

var (
	ErrInvalidItems    = errors.New("items must be greater than zero")
	ErrNoPackSizes     = errors.New("pack sizes cannot be empty")
	ErrInvalidPackSize = errors.New("all pack sizes must be greater than zero")
	ErrNoSolution      = errors.New("no valid pack combination found")
	ErrInvalidState    = errors.New("invalid state during solution reconstruction")
)

// Result represents the optimal pack combination for an order.
// This is a domain type with no serialization concerns.
type Result struct {
	Packs      map[int]int
	TotalItems int
	TotalPacks int
	Oversupply int
}

// CalculatePacks finds the optimal pack combination for the given order.
// Optimization rules (in order of priority):
// 1. Minimize total shipped items (avoid unnecessary oversupply)
// 2. Minimize the number of packs, given rule #1
// Tie-break: when pack count is equal, prefer larger packs for determinism.
func CalculatePacks(items int, packSizes []int) (Result, error) {
	if items <= 0 {
		return Result{}, ErrInvalidItems
	}

	// Normalize pack sizes: validate >0, dedupe, sort descending
	sizes, err := normalizePackSizes(packSizes)
	if err != nil {
		return Result{}, err
	}

	largestPack := sizes[0]

	// Start with items + largestPack as initial bound
	// Expand if no solution found (handles edge cases with unusual pack combinations)
	maxTarget := items + largestPack
	maxExpansions := 100

	for expansion := 0; expansion <= maxExpansions; expansion++ {
		result, found, err := solveDP(items, sizes, maxTarget)
		if err != nil {
			return Result{}, err
		}
		if found {
			return result, nil
		}
		maxTarget += largestPack
	}

	// Should not happen with valid pack sizes where gcd allows coverage
	return Result{}, ErrNoSolution
}

// normalizePackSizes validates >0, dedupes, and sorts pack sizes descending
func normalizePackSizes(packSizes []int) ([]int, error) {
	if len(packSizes) == 0 {
		return nil, ErrNoPackSizes
	}

	seen := make(map[int]struct{})
	var sizes []int

	for _, size := range packSizes {
		if size <= 0 {
			return nil, ErrInvalidPackSize
		}
		if _, ok := seen[size]; !ok {
			seen[size] = struct{}{}
			sizes = append(sizes, size)
		}
	}

	if len(sizes) == 0 {
		return nil, ErrNoPackSizes
	}

	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	return sizes, nil
}

// solveDP uses dynamic programming to find optimal pack combination
func solveDP(items int, sizes []int, maxTarget int) (Result, bool, error) {
	// dp[i] = minimum number of packs to make exactly i items, -1 if impossible
	dp := make([]int, maxTarget+1)
	for i := range dp {
		dp[i] = -1
	}
	dp[0] = 0

	// parent[i] = the pack size used to reach sum i with minimum packs
	parent := make([]int, maxTarget+1)

	// Fill DP table
	for i := 0; i <= maxTarget; i++ {
		if dp[i] == -1 {
			continue
		}
		for _, size := range sizes {
			next := i + size
			if next <= maxTarget {
				newPacks := dp[i] + 1
				// Tie-break: when pack count is equal, prefer larger packs for determinism
				if dp[next] == -1 ||
					newPacks < dp[next] ||
					(newPacks == dp[next] && size > parent[next]) {
					dp[next] = newPacks
					parent[next] = size
				}
			}
		}
	}

	// Find the smallest sum >= items that is achievable
	targetSum := -1
	for sum := items; sum <= maxTarget; sum++ {
		if dp[sum] != -1 {
			targetSum = sum
			break
		}
	}

	if targetSum == -1 {
		return Result{}, false, nil
	}

	// Reconstruct the solution
	packs := make(map[int]int)
	remaining := targetSum
	for remaining > 0 {
		size := parent[remaining]
		if size == 0 {
			return Result{}, false, ErrInvalidState
		}
		packs[size]++
		remaining -= size
	}

	totalPacks := 0
	for _, count := range packs {
		totalPacks += count
	}

	return Result{
		Packs:      packs,
		TotalItems: targetSum,
		TotalPacks: totalPacks,
		Oversupply: targetSum - items,
	}, true, nil
}
