package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	set := make(map[byte]struct{})

	longest, tail := 0, 0

	for head := range len(s) {
		ch := s[head]
		for {
			if _, ok := set[ch]; !ok {
				break
			}
			delete(set, s[tail])
			tail++
		}

		set[ch] = struct{}{}
		longest = max(longest, len(set))
	}

	return longest
}

func main() {
	fmt.Println(lengthOfLongestSubstring("abcabcbb")) // 3
	fmt.Println(lengthOfLongestSubstring("bbbbb"))    // 1
	fmt.Println(lengthOfLongestSubstring("pwwkew"))   // 3
	fmt.Println(lengthOfLongestSubstring(""))         // 0
	fmt.Println(lengthOfLongestSubstring("a"))        // 1
	fmt.Println(lengthOfLongestSubstring("abcdef"))   // 6
	fmt.Println(lengthOfLongestSubstring("abba"))     // 2
	fmt.Println(lengthOfLongestSubstring("dvdf"))     // 3
	fmt.Println(lengthOfLongestSubstring("a b c"))    // 3
}
