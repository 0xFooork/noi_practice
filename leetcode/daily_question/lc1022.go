package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func sumRootToLeaf(root *TreeNode) int {
	sum := 0
	value := 0
	stack := make([]*TreeNode, 0, 16)
	flag := make(map[*TreeNode]struct{}, 16)
	stack = append(stack, root)
	for {
		if len(stack) == 0 {
			break
		}
		node := stack[len(stack)-1]
		_, ok := flag[node]
		if !ok {
			// 回溯的场景注意别重复求和
			flag[node] = struct{}{}
			value += node.Val
		}
		// fmt.Println(node, value)
		if node.Left == nil && node.Right == nil {
			sum += value
			// fmt.Println(value, sum, len(stack), node.Val)
			value /= 2
			stack = stack[:len(stack)-1]
			continue
		}

		_, ok = flag[node.Left]
		if node.Left != nil && !ok {
			value *= 2
			stack = append(stack, node.Left)
			continue
		}

		_, ok = flag[node.Right]
		if node.Right != nil && !ok {
			value *= 2
			stack = append(stack, node.Right)
			continue
		}

		stack = stack[:len(stack)-1]
		value = (value - node.Val) / 2
		// fmt.Println(value, len(stack), node.Val)
	}
	return sum
}

func main() {
	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val: 0,
			Left: &TreeNode{
				Val: 0,
			},
			Right: &TreeNode{
				Val: 1,
			},
		},
		Right: &TreeNode{
			Val: 1,
			Left: &TreeNode{
				Val: 0,
			},
			Right: &TreeNode{
				Val: 1,
			},
		},
	}
	fmt.Println(sumRootToLeaf(root))
}
