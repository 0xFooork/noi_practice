package main

import "fmt"

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}

func minPathSum(grid [][]int) int {
	row, line := len(grid), len(grid[0])
	dp := make([][]int, row)
	for i := 0; i < row; i++ {
		dp[i] = make([]int, line)
		for j := 0; j < line; j++ {
			if j == 0 && i == 0 {
				dp[i][j] = grid[0][0]
			} else if j == 0 && i > 0 {
				dp[i][j] = dp[i-1][j] + grid[i][j]
			} else if i == 0 && j > 0 {
				dp[i][j] = dp[i][j-1] + grid[i][j]
			} else {
				dp[i][j] = min(dp[i-1][j], dp[i][j-1]) + grid[i][j]
			}
		}
	}
	return dp[row-1][line-1]
}

func main() {
	grid := [][]int{
		[]int{1, 3, 1},
		[]int{1, 5, 1},
		[]int{4, 2, 1},
	}
	fmt.Println(minPathSum(grid))
}
