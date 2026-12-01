package longestconsequtivesequence

func LongestConsecutive(nums []int) int {
	numMap := make(map[int]bool)
	for _, num := range nums {
		numMap[num] = true
	}

	longest := 0
	for _, num := range nums {
		if numMap[num-1] {
			continue
		}

		length := 1
		for numMap[num+length] {
			length++
		}

		longest = max(longest, length)
	}

	return longest
}
