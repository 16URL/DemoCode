func missingNumber(nums []int) int {
	// Напишите здесь свой код
	n := len(nums)
	total := n * (n + 1) / 2
	sum := 0
	for i := 0; i < n; i++ {
		sum += nums[i]
	}
	return total - sum
}