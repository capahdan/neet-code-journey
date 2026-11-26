package productexceptitself

func ProductExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)
	pref := make([]int, n)
	suff := make([]int, n)

	pref[0], suff[n-1] = 1, 1
	for i := 1; i < n; i++ {
		pref[i] = nums[i-1] * pref[i-1]
	}
	for i := n - 2; i >= 0; i-- {
		suff[i] = nums[i+1] * suff[i+1]
	}
	for i := 0; i < n; i++ {
		res[i] = pref[i] * suff[i]
	}
	return res
}

//  the intuition behind this algorithm is that we compute prefix all the number first then suffix all the number then multiply
//  this is O(n) time complexity and O(n) space complexity
//  for input = [1, 2, 3, 4]
//  result = [24, 12, 8, 6]
//  prefix it will be prefix = [1, 1, 2, 6]
//  suffix it will be suffix = [24, 12, 4, 1]
