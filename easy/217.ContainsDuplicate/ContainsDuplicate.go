package main

import "fmt"

func main() {
	fmt.Println(containsDuplicate([]int{1, 2, 3, 1}))
}

func containsDuplicate(nums []int) bool {
	elements := make(map[int]struct{}, len(nums))

	for _, v := range nums {
		if _, ok := elements[v]; ok {
			return true
		}
		elements[v] = struct{}{}
	}

	return false
}
