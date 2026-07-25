package shapes

import "fmt"

// Topic 2: structs, value vs pointer receivers, interfaces, Stringer, embedding.
// Fill in each TODO. Run: go -C go-refresher test -v ./02-structs-interfaces/...

// Rectangle has Width and Height.
type Rectangle struct {
	Width, Height float64
}

// Area returns the rectangle's area. Use a VALUE receiver — Area doesn't
// need to modify the rectangle, so it shouldn't take a pointer.
func (r Rectangle) Area() float64 {
	// TODO: implement
	return r.Width * r.Height
}

// Scale multiplies both Width and Height by factor, in place.
// This MUST use a POINTER receiver — otherwise it would mutate a copy
// and the caller would never see the change.
func (r *Rectangle) Scale(factor float64) {
	r.Width = r.Width * factor
	r.Height = r.Height * factor
	// TODO: implement
}

// String implements fmt.Stringer so Rectangle prints nicely, e.g.
// "Rectangle(3.00 x 4.00)". Use fmt.Sprintf with %.2f.
func (r Rectangle) String() string {
	// TODO: implement
	return fmt.Sprintf("Rectangle(%.2f x %.2f)", r.Width, r.Height)
}

// Shape is satisfied by anything with an Area() float64 method.
type Shape interface {
	Area() float64
}

// TotalArea sums the Area() of every shape in the slice.
func TotalArea(shapes []Shape) float64 {
	// TODO: implement
	acc := float64(0)
	for _, shape := range shapes {
		acc += shape.Area()
	}
	return acc
}

// Square embeds Rectangle, gaining its methods (Area, Scale, String) for free.
type Square struct {
	Rectangle
}

// NewSquare returns a Square with both sides equal to `side`.
// Hint: construct the embedded Rectangle with Width == Height == side.
func NewSquare(side float64) Square {
	// TODO: implement
	return Square{
		Rectangle{
			Width:  side,
			Height: side,
		},
	}
}

var _ = fmt.Sprintf // keep fmt imported until you use it above
