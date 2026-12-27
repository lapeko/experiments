package main

import "fmt"

func IsAnagram(s, t string) bool {
	return getKey(s) == getKey(t)
}

func getKey(s string) [26]int {
	var key [26]int
	for _, r := range s {
		key[r-'a']++
	}
	return key
}

func main() {
	fmt.Println(IsAnagram("anagram", "nagaram")) // true
	fmt.Println(IsAnagram("rat", "car"))         // false
	fmt.Println(IsAnagram("aab", "aba"))         // true
	fmt.Println(IsAnagram("a", "aa"))            // false
	fmt.Println(IsAnagram("", ""))               // true
	fmt.Println(IsAnagram("abc", "cba"))         // true
}
