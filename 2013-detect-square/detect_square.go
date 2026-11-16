package detectsquare

type Point struct {
	x int
	y int
}

type DetectSquare struct {
	cnt map[Point]int
}

func Constructor() DetectSquare {
	return DetectSquare{
		cnt: make(map[Point]int),
	}
}

func (this *DetectSquare) Add(point []int) {
	this.cnt[Point{
		x: point[0],
		y: point[1],
	}] += 1
}

func (this *DetectSquare) Count(point []int) int {
	px, py := point[0], point[1]
	res := 0

	for curr, v := range this.cnt {
		dx, dy := curr.x-px, curr.y-py
		if dx == 0 || abs(dx) != abs(dy) {
			continue
		}
		res += v * this.cnt[Point{px, curr.y}] * this.cnt[Point{curr.x, py}]
	}
	return res
}

func abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
}
