package containerwithmostwater

func maxArea(height []int) int {
	maxArea := 0
	l, r := 0, len(height)-1

	for l < r {
		h := height[l]
		if height[r] < h {
			h = height[r]
		}

		maxArea = max(maxArea, h*(r-l))
		if height[l] < height[r] {
			l++
		} else {
			r--
		}
	}

	return maxArea
}
