package main

import "fmt"

/*
2 4
dp[j] = dp[j]
dp[j] += dp[j-i]

j nums[i]
*/

func findCoins(numWays []int) []int {
	n := len(numWays)
	ans := make([]int, 0, n+1)
	f := make([]int, n+1)
	f[0] = 1
	for i := 1; i <= n; i++ {
		ways := numWays[i-1]
		if ways == f[i] {
			continue
		}
		if ways-1 != f[i] {
			return []int{}
		}
		ans = append(ans, i)
		// 现在得到了一个大小为 i 的物品，用 i 计算完全背包
		for j := i; j <= n; j++ {
			f[j] += f[j-i]
			//fmt.Println(j, i, f)
		}
		//fmt.Println(ans, f)
	}
	return ans
}

func main() {
	fmt.Println(findCoins([]int{0, 1, 0, 2, 0, 3, 0, 4, 0, 5}))
	fmt.Println(findCoins([]int{1, 2, 2, 3, 4}))
	fmt.Println(findCoins([]int{1, 2, 3, 4, 15}))
}
