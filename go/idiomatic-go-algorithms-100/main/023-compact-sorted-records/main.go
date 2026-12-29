package main

import (
	"fmt"
	"slices"
)

type User struct {
	ID   int
	Name string
}

// Remove duplicate user records from a slice sorted by ID.
//
// Requirements
// - Records with the same ID are considered duplicates.
// - Keep the first occurrence of each ID.
// - Preserve the original order.
// - Perform the operation in place.
// - Time complexity O(n), auxiliary space O(1).

func CompactUsers(users []User) []User {
	return slices.CompactFunc(users, func(a, b User) bool {
		return a.ID == b.ID
	})
}

func main() {
	users := []User{
		{1, "Alice"},
		{1, "Anna"},
		{2, "Bob"},
		{3, "John"},
		{3, "Mike"},
		{3, "David"},
		{4, "Alex"},
	}

	fmt.Println(CompactUsers(users))                      // [{1 Alice} {2 Bob} {3 John} {4 Alex}]
	fmt.Println(CompactUsers([]User{{1, "A"}, {1, "B"}})) // [{1 A}]
	fmt.Println(CompactUsers([]User{}))                   // []
}
