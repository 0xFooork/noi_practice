package main

import (
	"fmt"
	"sort"
)

func findLHS(nums []int) int {
	sort.Ints(nums)
	i, j, result, numsLen := 0, 1, 0, len(nums)
	for j < numsLen {
		sub := nums[j] - nums[i]
		if sub == 1 {
			if j-i+1 > result {
				result = j - i + 1
			}
		} else if sub > 1 {
			i++
			continue
		}
		j++
	}
	return result
}

func main() {
	fmt.Println(findLHS([]int{1, 3, 2, 2, 5, 2, 3, 7}))
	fmt.Println(findLHS([]int{1, 2, 3, 4}))
	fmt.Println(findLHS([]int{1, 1, 1, 1}))
}
