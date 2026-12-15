package main

import (
	"fmt"
)

const ALPHABET_SIZE = 26

func groupAnagrams(strs []string) [][]string {
	m := make(map[[ALPHABET_SIZE]int][]string)

	for _, str := range strs {
		key := genKey(str)
		m[key] = append(m[key], str)
	}

	res := make([][]string, len(m))

	i := 0
	for _, v := range m {
		res[i] = v
		i++
	}

	return res
}

func genKey(word string) [ALPHABET_SIZE]int {
	keySlice := [ALPHABET_SIZE]int{}

	for i := range len(word) {
		keySlice[word[i]-'a']++
	}

	return keySlice
}

func main() {
	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}))
	// [[eat tea ate] [tan nat] [bat]]

	fmt.Println(groupAnagrams([]string{""}))
	// [[""]]

	fmt.Println(groupAnagrams([]string{"a"}))
	// [[a]]

	fmt.Println(groupAnagrams([]string{"abc", "bca", "cab", "xyz"}))
	// [[abc bca cab] [xyz]]

	fmt.Println(groupAnagrams([]string{"aab", "aba", "abb", "baa"}))
	// [[aab aba baa] [abb]]

	fmt.Println(groupAnagrams([]string{"abc", "abc", "abc"}))
	// [[abc abc abc]]

	fmt.Println(groupAnagrams([]string{"a", "b", "c"}))
	// [[a] [b] [c]]
}
