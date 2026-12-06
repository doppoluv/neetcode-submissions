/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {
	if root == nil {
		return true
	}

    l := score(root.Left, 1)
	r := score(root.Right, 1)

	if l == -1 || r == -1 || l > r && l - r > 1 || r > l && r - l > 1 {
		return false
	}

	return true
}

func score(root *TreeNode, deep int) int {
	if root == nil || deep == -1 {
		return deep
	}

	deep++

	l := score(root.Left, deep)
	r := score(root.Right, deep)

	if l > r && l - r > 1 || r > l && r - l > 1 {
		return -1
	}

	return max(l, r)
} 