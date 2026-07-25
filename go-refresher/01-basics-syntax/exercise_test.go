package basics

import "testing"

func TestGrade(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{95, "A"},
		{90, "A"},
		{85, "B"},
		{80, "B"},
		{75, "C"},
		{70, "C"},
		{50, "F"},
	}
	for _, c := range cases {
		if got := Grade(c.score); got != c.want {
			t.Errorf("Grade(%d) = %q, want %q", c.score, got, c.want)
		}
	}
}

func TestSumAll(t *testing.T) {
	if got := SumAll(); got != 0 {
		t.Errorf("SumAll() = %d, want 0", got)
	}
	if got := SumAll(1, 2, 3); got != 6 {
		t.Errorf("SumAll(1,2,3) = %d, want 6", got)
	}
}

func TestDivMod(t *testing.T) {
	q, r := DivMod(17, 5)
	if q != 3 || r != 2 {
		t.Errorf("DivMod(17,5) = (%d,%d), want (3,2)", q, r)
	}
}

func TestSafeDivide(t *testing.T) {
	result, err := SafeDivide(10, 2)
	if err != nil || result != 5 {
		t.Errorf("SafeDivide(10,2) = (%d,%v), want (5,nil)", result, err)
	}

	_, err = SafeDivide(10, 0)
	if err == nil {
		t.Errorf("SafeDivide(10,0) expected an error, got nil")
	}
}

func TestIsWeekend(t *testing.T) {
	weekend := map[Weekday]bool{
		Sunday: true, Monday: false, Tuesday: false, Wednesday: false,
		Thursday: false, Friday: false, Saturday: true,
	}
	for d, want := range weekend {
		if got := IsWeekend(d); got != want {
			t.Errorf("IsWeekend(%d) = %v, want %v", d, got, want)
		}
	}
}
