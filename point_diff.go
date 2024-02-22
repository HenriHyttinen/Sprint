package sprint


type Point struct {
	x, y int
}

func PointDiff(p1, p2 Point) Point {
	if p1.x > p2.x || (p1.x == p2.x && p1.y > p2.y) {
		return p1
	} else {
		return p2
	}

}