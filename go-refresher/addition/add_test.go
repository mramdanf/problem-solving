package addition

import "testing"

func TestAdd(t *testing.T) {
	cases := []struct {
		a    int
		b    int
		want int
	}{
		{a: 2, b: 3, want: 5},
	}
	for _, c := range cases {
		if got := Add(c.a, c.b); got != c.want {
			t.Errorf("got %d, want %d", got, c.want)
		}
	}
}
