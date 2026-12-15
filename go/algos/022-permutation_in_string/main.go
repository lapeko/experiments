package main

import "fmt"

func checkInclusion(s1, s2 string) bool {
	size := len(s1)

	if len(s2) < size {
		return false
	}

	mainKey := getKey(s1, 0, size)
	key := getKey(s2, 0, size)

	if key == mainKey {
		return true
	}

	for i := 0; i < len(s2)-size; i++ {
		key[s2[i]-'a']--
		key[s2[i+size]-'a']++
		if key == mainKey {
			return true
		}
	}

	return false
}

const ALPHABET_SIZE = 26

func getKey(str string, start, end int) [ALPHABET_SIZE]int {
	arr := [ALPHABET_SIZE]int{}
	for i := start; i < end; i++ {
		arr[str[i]-'a']++
	}
	return arr
}

func main() {
	fmt.Println(checkInclusion("ab", "eidbaooo")) // true
	fmt.Println(checkInclusion("ab", "eidboaoo")) // false
	fmt.Println(checkInclusion("abc", "xxcbayy")) // true
	fmt.Println(checkInclusion("abc", "ab"))      // false
	fmt.Println(checkInclusion("a", "a"))         // true
	fmt.Println(checkInclusion("a", "b"))         // false
	fmt.Println(checkInclusion("aab", "xxaba"))   // true
	fmt.Println(checkInclusion("aab", "xxabb"))   // false
	fmt.Println(checkInclusion("abc", "acb"))     // true
	fmt.Println(checkInclusion("adc", "dcda"))    // true
	fmt.Println(checkInclusion("abc", "axbyc"))   // false
}
