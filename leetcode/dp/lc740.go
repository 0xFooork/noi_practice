package main

import (
	"fmt"
)

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func deleteAndEarn(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}

	maxNum := 0
	for _, num := range nums {
		maxNum = max(num, maxNum)
	}
	data := make([]int, maxNum+1)
	for _, num := range nums {
		data[num] += num
	}

	x, y := data[0], max(data[0], data[1])
	for i := 2; i < maxNum+1; i++ {
		x, y = y, max(data[i]+x, y)
	}
	return y
}

func main() {
	fmt.Println(deleteAndEarn([]int{3, 4, 2}))
	fmt.Println(deleteAndEarn([]int{2, 2, 3, 3, 3, 4}))
}
