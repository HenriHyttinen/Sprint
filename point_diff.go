package sprint

type Point struct {
    X    float32
    Y    float32
    Text string
}

func PointDiff(p1, p2 Point) Point {
    distSq1 := p1.X*p1.X + p1.Y*p1.Y
    distSq2 := p2.X*p2.X + p2.Y*p2.Y

    if distSq1 >= distSq2 {
        return p1
    }
    return p2
}