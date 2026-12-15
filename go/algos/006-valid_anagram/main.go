package main

import "fmt"

func validAnagram(line1, line2 string) bool {
	set := make(map[rune]int)

	for _, ch := range line1 {
		set[ch] = set[ch] + 1
	}

	for _, ch := range line2 {
		set[ch] = set[ch] - 1
	}

	for _, v := range set {
		if v != 0 {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(validAnagram("anagram", "nagaram")) // true
	fmt.Println(validAnagram("rat", "car"))         // false
}
