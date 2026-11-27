package twosum

// TwoSum trả về index của hai phần tử cộng lại bằng target.
// Một đáp án duy nhất, không dùng lại cùng một index.
// O(n) time, O(n) space.
func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int, len(nums))
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			return []int{j, i}
		}
		seen[n] = i
	}
	return nil
}
