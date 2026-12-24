package main

import "fmt"

// - Use map[int][]string.
// - Preserve the original order within each group.
// - Do not explicitly check whether a key exists.
// - Assume all words contain only ASCII characters.
func GroupByLength(words []string) map[int][]string {
	grouped := make(map[int][]string)

	for _, w := range words {
		grouped[len(w)] = append(grouped[len(w)], w)
	}

	return grouped
}

func main() {
	fmt.Println(GroupByLength([]string{"go", "cat", "dog", "hi", "a"})) // map[1:[a] 2:[go hi] 3:[cat dog]]
	fmt.Println(GroupByLength([]string{"abc", "def", "ghi"}))           // map[3:[abc def ghi]]
	fmt.Println(GroupByLength([]string{"", "a", ""}))                   // map[0:[ ] 1:[a]]
	fmt.Println(GroupByLength([]string{}))                              // map[]
}
