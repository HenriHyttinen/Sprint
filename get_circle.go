package sprint


type Circle struct {
	Radius    float64
	Diameter  float64
	Area      float64
	Perimeter float64
}

func GetCircle(radius float64) Circle {
	const pi = 3.14
	diameter := 2 * radius
	area := pi * radius * radius
	perimeter := 2 * pi * radius
	return Circle{radius, diameter, area, perimeter}
}