package hash

// LeetCode1
// 1. 两数之和
func twoSum(nums []int, target int) []int {
	res := make([]int, 2)
	m := make(map[int]int)
	for i, k := range nums {
		if x, ok := m[target-k]; ok {
			return []int{i, x}
		}
		m[k] = i
	}
	return res
}
