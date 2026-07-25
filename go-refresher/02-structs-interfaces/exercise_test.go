package shapes

import "testing"

func TestArea(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	if got := r.Area(); got != 12 {
		t.Errorf("Area() = %v, want 12", got)
	}
}

func TestScale(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	r.Scale(2)
	if r.Width != 6 || r.Height != 8 {
		t.Errorf("after Scale(2), got %+v, want Width=6 Height=8", r)
	}
}

func TestString(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	want := "Rectangle(3.00 x 4.00)"
	if got := r.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{
		Rectangle{Width: 2, Height: 3},
		Rectangle{Width: 4, Height: 5},
	}
	if got := TotalArea(shapes); got != 26 {
		t.Errorf("TotalArea() = %v, want 26", got)
	}
}

func TestSquare(t *testing.T) {
	sq := NewSquare(5)
	// Square gets Area() for free via embedding Rectangle.
	if got := sq.Area(); got != 25 {
		t.Errorf("Square(5).Area() = %v, want 25", got)
	}
	// A Square should satisfy Shape too, since it embeds Rectangle.
	var s Shape = sq
	if got := s.Area(); got != 25 {
		t.Errorf("Square as Shape: Area() = %v, want 25", got)
	}
}
