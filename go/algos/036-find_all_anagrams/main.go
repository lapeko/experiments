package main

import "fmt"

func findAnagrams(s string, p string) []int {
	res := []int{}

	if len(s) < len(p) {
		return res
	}

	size := len(p)
	targetKey, key := genKey(p), genKey(s[:size])

	if key == targetKey {
		res = append(res, 0)
	}

	for i := range len(s) - size {
		key[s[i]-'a']--
		key[s[i+size]-'a']++

		if targetKey == key {
			res = append(res, i+1)
		}
	}

	return res
}

func genKey(s string) [26]int {
	res := [26]int{}
	for i := range len(s) {
		res[s[i]-'a']++
	}
	return res
}

func main() {
	fmt.Println(findAnagrams("cbaebabacd", "abc")) // [0 6]
	fmt.Println(findAnagrams("abab", "ab"))        // [0 1 2]
	fmt.Println(findAnagrams("aaaa", "aa"))        // [0 1 2]
	fmt.Println(findAnagrams("abc", "abc"))        // [0]
	fmt.Println(findAnagrams("abc", "abcd"))       // []
	fmt.Println(findAnagrams("abc", "d"))          // []
	fmt.Println(findAnagrams("a", "a"))            // [0]
	fmt.Println(findAnagrams("baa", "aa"))         // [1]
	fmt.Println(findAnagrams("abcabc", "abc"))     // [0 1 2 3]
	fmt.Println(findAnagrams("aabbaa", "aab"))     // [0 3]
	fmt.Println(findAnagrams("abacbabc", "abc"))   // [1 2 3 5]
	fmt.Println(findAnagrams("abcdef", "fed"))     // [3]
}
