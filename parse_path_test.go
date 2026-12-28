package svg

import (
	"slices"
	"testing"
)

func TestReadFloat(t *testing.T) {
	c := new(pathCursor)

	fStr := "23.4.56"
	err := c.readFloat(fStr)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.points) != 2 || c.points[0] != 23.4 || c.points[1] != 0.56 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil

	fStr = "23.4"
	err = c.readFloat(fStr)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.points) != 1 || c.points[0] != 23.4 {
		t.Error("read float failed", fStr)
	}
	c.points = nil

	fStr = "23"
	err = c.readFloat(fStr)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.points) != 1 || c.points[0] != 23.0 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = ".4"
	err = c.readFloat(fStr)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.points) != 1 || c.points[0] != 0.4 {
		t.Error("read float failed", fStr, c.points)
	}

	c.points = nil
	fStr = "23.4.56.67.32"
	err = c.readFloat(fStr)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.points) != 4 || c.points[0] != 23.4 || c.points[1] != 0.56 ||
		c.points[2] != 0.67 || c.points[3] != 0.32 {
		t.Error("read float failed", fStr, c.points)
	}
}

func TestRepeatedArcParameters(t *testing.T) {
	for _, tc := range []struct {
		name, implicit, explicit string
	}{
		{
			"absolute",
			"M10 10 A15 10 0 0 1 25 20 30 20 30 1 0 50 35",
			"M10 10 A15 10 0 0 1 25 20 A30 20 30 1 0 50 35",
		},
		{
			"relative",
			"M10 10 a15 10 0 0 1 15 10 30 20 30 1 0 25 15 l5 0",
			"M10 10 a15 10 0 0 1 15 10 a30 20 30 1 0 25 15 l5 0",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got, want pathCursor
			if err := got.compilePath(tc.implicit); err != nil {
				t.Fatal(err)
			}
			if err := want.compilePath(tc.explicit); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.path, want.path) {
				t.Errorf("implicit arc sequence differs from explicit commands:\ngot  %v\nwant %v", got.path, want.path)
			}
		})
	}
}
