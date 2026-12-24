package main

import (
	"fmt"
	"maps"
	"slices"
)

func GroupAnagrams(words []string) [][]string {
	m := make(map[[26]int][]string)
	for _, w := range words {
		k := getKey(w)
		m[k] = append(m[k], w)
	}
	return slices.Collect(maps.Values(m))
}

func getKey(s string) [26]int {
	var key [26]int
	for _, r := range s {
		key[r-'a']++
	}
	return key
}

func main() {
	fmt.Println(GroupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})) // [[eat tea ate] [tan nat] [bat]] in any group order
	fmt.Println(GroupAnagrams([]string{"abc", "bca", "cab"}))                      // [[abc bca cab]]
	fmt.Println(GroupAnagrams([]string{"a", "b", "a"}))                            // [[a a] [b]] in any group order
	fmt.Println(GroupAnagrams([]string{}))                                         // []
}
