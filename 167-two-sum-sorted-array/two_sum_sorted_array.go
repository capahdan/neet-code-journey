package twosumsortedarray

// Two Pointer Solution
func TwoSum(numbers []int, target int) []int {
	i := 0
	j := len(numbers) - 1

	for i < j {
		sum := numbers[i] + numbers[j]

		switch {
		case sum == target:
			return []int{i + 1, j + 1}
		case sum < target:
			i++
		case sum > target:
			j--
		}

	}
	return []int{}
}

// Binary Search solution
// func TwoSum(numbers []int, target int) []int {

// 	for i := 0; i < len(numbers); i++ {
// 		l := i + 1
// 		r := len(numbers) - 1
// 		temp := target - numbers[i]

// 		for l <= r {
// 			mid := l + (r-l)/2
// 			if numbers[mid] == temp {
// 				return []int{i + 1, mid + 1}
// 			} else if numbers[mid] < temp {
// 				l = mid + 1
// 			} else {
// 				r = mid - 1
// 			}
// 		}

// 	}

// 	return []int{}
// }
