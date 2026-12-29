package main

import (
	"cmp"
	"fmt"
	"slices"
)

// Task
// Sort players according to the following ranking rules.
//
// Requirements
// - Higher score comes first.
// - For equal scores, fewer attempts come first.
// - For equal scores and attempts, sort alphabetically by name.
// - Sort the input slice in place.
// - Time complexity O(n log n).

type Player struct {
	Name     string
	Score    int
	Attempts int
}

func Rank(players []Player) {
	slices.SortFunc(players, func(x, y Player) int {
		return cmp.Or(
			-cmp.Compare(x.Score, y.Score),
			cmp.Compare(x.Attempts, y.Attempts),
			cmp.Compare(x.Name, y.Name),
		)
	})
}

func main() {
	players := []Player{
		{"John", 100, 3},
		{"Alice", 100, 2},
		{"Bob", 100, 2},
		{"Mike", 120, 5},
		{"David", 90, 1},
		{"Alex", 120, 3},
	}

	Rank(players)

	for _, p := range players {
		fmt.Println(p)
	}

	// {Alex 120 3}
	// {Mike 120 5}
	// {Alice 100 2}
	// {Bob 100 2}
	// {John 100 3}
	// {David 90 1}
}
