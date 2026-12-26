func getConcatenation(nums []int) []int {
    n := len(nums)
	result := make([]int, n*2)
	for i := range nums {
		result[i] = nums[i]
		result[i + n] = nums[i]
	}

	return result
}
