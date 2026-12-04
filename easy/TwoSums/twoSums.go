package main

import "fmt"

func main() {
	fmt.Println([]int{2, 7, 11, 15}, 6)
}

func twoSum(nums []int, target int) []int {
	res := make([]int, 2)
	for i, v := range nums {
		remains := target - v
		for j := i + 1; j <= len(nums)-1; j++ {
			if nums[j] == remains {
				res = []int{i, j}
			}
		}
	}
	return res
}
