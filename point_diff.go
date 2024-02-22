package sprint


// Point represents a point in space.
type Point struct {
    X int
    Y int
}

// New returns a Point based on X and Y positions on a graph.
func New(x int, y int) Point {
    return Point{x, y}
}

// PointDiff returns the point that is further ahead in the X/Y coordinates.
func PointDiff(p1, p2 Point) Point {
    // Check the X coordinates first
    if p1.X > p2.X {
        return p1
    } else if p2.X > p1.X {
        return p2
    }

    // If X coordinates are equal, check Y coordinates
    if p1.Y >= p2.Y {
        return p1
    }
    return p2
}
