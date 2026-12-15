package main

import "fmt"

func characterReplacement(s string, k int) int {
	l, r, res := -1, -1, 0
	a := [26]int{}

	for r < len(s)-1 {
		r++
		a[s[r]-'A']++
		for getDelta(a) > k {
			l++
			a[s[l]-'A']--
		}
		res = max(res, r-l)
	}

	return res
}

func getDelta(a [26]int) int {
	m, sum := 0, 0
	for _, n := range a {
		m = max(m, n)
		sum += n
	}
	return sum - m
}

func main() {
	fmt.Println(characterReplacement("ABAB", 2))     // 4
	fmt.Println(characterReplacement("AABABBA", 1))  // 4
	fmt.Println(characterReplacement("AAAA", 0))     // 4
	fmt.Println(characterReplacement("ABCD", 0))     // 1
	fmt.Println(characterReplacement("ABCD", 2))     // 3
	fmt.Println(characterReplacement("ABCD", 4))     // 4
	fmt.Println(characterReplacement("A", 0))        // 1
	fmt.Println(characterReplacement("AABB", 1))     // 3
	fmt.Println(characterReplacement("BAAA", 0))     // 3
	fmt.Println(characterReplacement("ABBBAC", 2))   // 5
	fmt.Println(characterReplacement("AAABBC", 2))   // 5
	fmt.Println(characterReplacement("ABCDE", 1))    // 2
	fmt.Println(characterReplacement("AABBAABB", 2)) // 6
	fmt.Println(characterReplacement("ABBB", 1))     // 4
}
