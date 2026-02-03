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
	dp := make([]int, maxTarget+1)
	for i := range dp {
		dp[i] = -1
	}
	dp[0] = 0

	parent := make([]int, maxTarget+1)

	for i := 0; i <= maxTarget; i++ {
		if dp[i] == -1 {
			continue
		}
		for _, size := range sizes {
			next := i + size
			if next > maxTarget {
				continue
			}

			packs := dp[i] + 1
			if dp[next] == -1 ||
				packs < dp[next] ||
				(packs == dp[next] && size > parent[next]) {
				dp[next] = packs
				parent[next] = size
			}
		}
	}

	target := -1
	for sum := items; sum <= maxTarget; sum++ {
		if dp[sum] != -1 {
			target = sum
			break
		}
	}

	if target == -1 {
		return Result{}, false, nil
	}

	packs := make(map[int]int)
	for cur := target; cur > 0; {
		size := parent[cur]
		if size == 0 {
			return Result{}, false, ErrInvalidState
		}
		packs[size]++
		cur -= size
	}

	totalPacks := 0
	for _, c := range packs {
		totalPacks += c
	}

	return Result{
		Packs:      packs,
		TotalItems: target,
		TotalPacks: totalPacks,
		Oversupply: target - items,
	}, true, nil
}
