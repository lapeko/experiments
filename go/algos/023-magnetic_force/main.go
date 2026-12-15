package main

import (
	"fmt"
	"slices"
)

func maxDistance(positions []int, m int) int {
	positionCopy := slices.Clone(positions)
	slices.Sort(positionCopy)

	minForce, maxForce := 1, positionCopy[len(positionCopy)-1]-positionCopy[0]

	for minForce <= maxForce {
		force := (minForce + maxForce) / 2
		if canBePlaced(positionCopy, force, m) {
			minForce = force + 1
		} else {
			maxForce = force - 1
		}
	}

	return maxForce
}

func canBePlaced(positions []int, minForce, m int) bool {
	lastPos := positions[0]
	m--

	for _, pos := range positions[1:] {
		if pos-lastPos >= minForce {
			m--
			lastPos = pos
		}
		if m == 0 {
			return true
		}
	}

	return false
}

func main() {
	fmt.Println(maxDistance([]int{1, 2, 3, 4, 7}, 3))             // 3
	fmt.Println(maxDistance([]int{5, 4, 3, 2, 1, 1000000000}, 2)) // 999999999
	fmt.Println(maxDistance([]int{1, 2}, 2))                      // 1
	fmt.Println(maxDistance([]int{1, 10}, 2))                     // 9
	fmt.Println(maxDistance([]int{1, 2, 3, 4, 5}, 5))             // 1
	fmt.Println(maxDistance([]int{1, 5, 9, 13}, 3))               // 4
	fmt.Println(maxDistance([]int{1, 5, 9, 13}, 2))               // 12
	fmt.Println(maxDistance([]int{10, 1, 7, 4}, 4))               // 3
	fmt.Println(maxDistance([]int{1, 2, 8, 4, 9}, 3))             // 3
	fmt.Println(maxDistance([]int{1, 3, 6, 10, 15}, 3))           // 5
}
