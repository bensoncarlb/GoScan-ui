package field

import "testing"

func TestStandardizeRegion_SecondPointDownRight(t *testing.T) {
	r := &RegionRow{X1: 10, Y1: 10}
	StandardizeRegion(r, 20, 30)
	if r.X1 != 10 || r.Y1 != 10 || r.X2 != 20 || r.Y2 != 30 {
		t.Fatalf("got %+v, want X1=10 Y1=10 X2=20 Y2=30", r)
	}
}

func TestStandardizeRegion_SecondPointUpLeft(t *testing.T) {
	r := &RegionRow{X1: 20, Y1: 30}
	StandardizeRegion(r, 10, 10)
	if r.X1 != 10 || r.Y1 != 10 || r.X2 != 20 || r.Y2 != 30 {
		t.Fatalf("got %+v, want X1=10 Y1=10 X2=20 Y2=30", r)
	}
}

func TestStandardizeRegion_Mixed(t *testing.T) {
	r := &RegionRow{X1: 20, Y1: 10}
	StandardizeRegion(r, 10, 30)
	if r.X1 != 10 || r.Y1 != 10 || r.X2 != 20 || r.Y2 != 30 {
		t.Fatalf("got %+v, want X1=10 Y1=10 X2=20 Y2=30", r)
	}
}

func TestDeleteRegion_Middle(t *testing.T) {
	s := []RegionRow{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	s = DeleteRegion(s, 1)
	if len(s) != 3 {
		t.Fatalf("len = %d, want 3", len(s))
	}
	if s[0].Name != "a" || s[1].Name != "c" {
		t.Fatalf("got %+v, want [a c <zero>]", s)
	}
	if s[2].Name != "" {
		t.Fatalf("trailing slot = %+v, want zero value", s[2])
	}
}

func TestDeleteRegion_First(t *testing.T) {
	s := []RegionRow{{Name: "a"}, {Name: "b"}}
	s = DeleteRegion(s, 0)
	if s[0].Name != "b" {
		t.Fatalf("got %+v, want [b <zero>]", s)
	}
	if s[1].Name != "" {
		t.Fatalf("trailing slot = %+v, want zero value", s[1])
	}
}

func TestDeleteRegion_Last(t *testing.T) {
	s := []RegionRow{{Name: "a"}, {Name: "b"}}
	s = DeleteRegion(s, 1)
	if s[0].Name != "a" {
		t.Fatalf("got %+v, want [a <zero>]", s)
	}
	if s[1].Name != "" {
		t.Fatalf("trailing slot = %+v, want zero value", s[1])
	}
}

func TestDeleteRegion_OutOfBounds(t *testing.T) {
	s := []RegionRow{{Name: "a"}}
	got := DeleteRegion(s, 5)
	if len(got) != 1 || got[0].Name != "a" {
		t.Fatalf("DeleteRegion(s, 5) = %+v, want unchanged", got)
	}
	got = DeleteRegion(s, -1)
	if len(got) != 1 || got[0].Name != "a" {
		t.Fatalf("DeleteRegion(s, -1) = %+v, want unchanged", got)
	}
}
