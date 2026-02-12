package main

import (
	"fmt"
	"sort"
)

func maxSubsequence(nums []int, k int) []int {
	numsLen := len(nums)
	orderNums := make([][2]int, numsLen)
	for i := 0; i < numsLen; i++ {
		orderNums[i] = [2]int{nums[i], i}
	}
	sort.Slice(orderNums, func(i, j int) bool {
		return orderNums[i][0] < orderNums[j][0]
	})
	sub := numsLen - k
	m := make(map[int]struct{}, sub)
	for i := 0; i < sub; i++ {
		m[orderNums[i][1]] = struct{}{}
	}
	result := make([]int, 0, numsLen)
	for i := 0; i < numsLen; i++ {
		if _, ok := m[i]; ok {
			continue
		}
		result = append(result, nums[i])
	}
	return result
}

func main() {

	fmt.Println(maxSubsequence([]int{2, 1, 3, 3}, 2))
	fmt.Println(maxSubsequence([]int{-1, -2, 3, 4}, 3))
	fmt.Println(maxSubsequence([]int{3, 4, 3, 3}, 2))

	fmt.Println(maxSubsequence([]int{33, -27, -9, -83, 48}, 2))
}
