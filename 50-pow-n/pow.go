package pown

func myPow(x float64, n int) float64 {
	isNegativeValue := false
	if n < 0 {
		n = -n
		isNegativeValue = true
	}

	result := pow(x, n)
	if isNegativeValue {
		return 1 / result
	}
	return result
}

func pow(x float64, n int) float64 {
	result := 1.0

	for n > 0 {
		if n%2 == 1 { // current bit is set, multiply it in
			result *= x
		}
		x *= x // square the base for the next bit
		n /= 2
	}

	return result
}

func powRecursive(x float64, n int) float64 {
	if n == 0 {
		return 1
	}

	half := powRecursive(x, n/2)

	if n%2 == 0 {
		return half * half
	}
	return half * half * x
}
