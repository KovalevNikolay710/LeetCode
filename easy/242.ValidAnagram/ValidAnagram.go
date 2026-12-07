package main

import "fmt"

func main() {
	fmt.Println(isAnagram("anagram", "nagaram"))
}

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	wordMap := make(map[rune]int, len(s))
	for _, r := range s {
		wordMap[r]++
	}

	for _, r := range t {
		wordMap[r]--
		v, ok := wordMap[r]
		if v < 0 || !ok {
			return false
		}
	}
	return true
}
