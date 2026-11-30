package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// DFS
// time complexity: O(N)
// space complexity: O(N)
func inorderTraversal(root *TreeNode) []int {
	var result []int
	var dfs func(*TreeNode)
	dfs = func(n *TreeNode) {
		if n == nil {
			return
		}

		dfs(n.Left)
		result = append(result, n.Val)
		dfs(n.Right)
	}

	dfs(root)
	return result
}

// Stack
// time complexity: O(N)
// space complexity: O(N)
func inorderTraversal2(root *TreeNode) []int {
	var result []int
	var stack []*TreeNode

	curr := root
	for curr != nil || len(stack) > 0 {
		for curr != nil {
			stack = append(stack, curr)
			curr = curr.Left
		}

		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		result = append(result, curr.Val)
		curr = curr.Right
	}

	return result
}
