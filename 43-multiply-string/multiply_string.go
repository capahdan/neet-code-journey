package multiplystring

import (
	"strconv"
)

func multiply(num1 string, num2 string) string {

	arr := make([]int, len(num1)+len(num2))
	idx := 0
	reset := 0
	for i := len(num2) - 1; i >= 0; i-- {
		iInt, _ := strconv.Atoi(string(num2[i]))
		var carry int
		for j := len(num1) - 1; j >= 0; j-- {
			jInt, _ := strconv.Atoi(string(num1[j]))
			times := iInt * jInt

			times += carry + arr[idx]

			modulo := times % 10
			carry = times / 10

			arr[idx] = modulo
			idx++
		}

		if carry > 0 {
			arr[idx] = carry
			idx++
		}
		idx = reset + 1
		reset += 1
	}

	return parseArrayToString(arr)

}

func parseArrayToString(nums []int) string {
	result := ""

	idx := len(nums) - 1
	if nums[idx] == 0 {
		idx = len(nums) - 2
	}

	for i := idx; i >= 0; i-- {
		numStr := strconv.Itoa(nums[i])
		result += numStr
	}

	return result
}
