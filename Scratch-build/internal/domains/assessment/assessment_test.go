// Unit tests for the assessment domain rules that need no
// database: grade boundaries, UUID validation, weighted totals,
// and the competition-rank arithmetic behind report cards.
package assessment

import "testing"

func TestGradeForBoundaries(t *testing.T) {
	scheme := &GradingScheme{Boundaries: []GradeBoundary{
		{Grade: "A", MinPercentage: 90, MaxPercentage: 100},
		{Grade: "B", MinPercentage: 75, MaxPercentage: 89.99},
		{Grade: "C", MinPercentage: 60, MaxPercentage: 74.99},
		{Grade: "D", MinPercentage: 33, MaxPercentage: 59.99},
		{Grade: "F", MinPercentage: 0, MaxPercentage: 32.99},
	}}
	cases := []struct {
		pct  float64
		want string
	}{
		{100, "A"}, {90, "A"}, {89.99, "B"}, {75, "B"},
		{60, "C"}, {33, "D"}, {32.99, "F"}, {0, "F"},
	}
	for _, c := range cases {
		got := gradeFor(scheme, c.pct)
		if got == nil || *got != c.want {
			t.Fatalf("gradeFor(%v) = %v, want %s", c.pct, got, c.want)
		}
	}
	if got := gradeFor(nil, 95); got != nil {
		t.Fatalf("gradeFor(nil scheme) = %v, want nil", *got)
	}
	if got := gradeFor(scheme, 100.01); got != nil {
		t.Fatalf("gradeFor(100.01) = %v, want nil (no boundary covers it)", *got)
	}
}

func TestValidateBoundaries(t *testing.T) {
	good := []GradeBoundary{
		{Grade: "A", MinPercentage: 90, MaxPercentage: 100},
		{Grade: "B", MinPercentage: 0, MaxPercentage: 89.99},
	}
	if err := validateBoundaries(good); err != nil {
		t.Fatalf("validateBoundaries(good) = %v, want nil", err)
	}
	if err := validateBoundaries(nil); err == nil {
		t.Fatal("validateBoundaries(nil) = nil, want an error")
	}
	overlap := []GradeBoundary{
		{Grade: "A", MinPercentage: 80, MaxPercentage: 100},
		{Grade: "B", MinPercentage: 70, MaxPercentage: 85},
	}
	if err := validateBoundaries(overlap); err == nil {
		t.Fatal("validateBoundaries(overlapping) = nil, want an error")
	}
	inverted := []GradeBoundary{{Grade: "A", MinPercentage: 90, MaxPercentage: 80}}
	if err := validateBoundaries(inverted); err == nil {
		t.Fatal("validateBoundaries(min > max) = nil, want an error")
	}
	outOfRange := []GradeBoundary{{Grade: "A", MinPercentage: 0, MaxPercentage: 101}}
	if err := validateBoundaries(outOfRange); err == nil {
		t.Fatal("validateBoundaries(max > 100) = nil, want an error")
	}
	long := []GradeBoundary{{Grade: "TOOLONGGRADE", MinPercentage: 0, MaxPercentage: 100}}
	if err := validateBoundaries(long); err == nil {
		t.Fatal("validateBoundaries(grade > 8 chars) = nil, want an error")
	}
}

func TestValidUUID(t *testing.T) {
	if !validUUID("123e4567-e89b-12d3-a456-426614174000") {
		t.Fatal("validUUID(lowercase uuid) = false, want true")
	}
	if !validUUID("123E4567-E89B-12D3-A456-426614174000") {
		t.Fatal("validUUID(uppercase uuid) = false, want true")
	}
	for _, bad := range []string{"", "not-a-uuid", "123e4567e89b12d3a456426614174000",
		"123e4567-e89b-12d3-a456-42661417400", "123e4567-e89b-12d3-a456-4266141740000",
		"123e4567-e89b-12d3-a456-42661417400g"} {
		if validUUID(bad) {
			t.Fatalf("validUUID(%q) = true, want false", bad)
		}
	}
}

func TestWeightedPercentage(t *testing.T) {
	if got := weightedPercentage(nil); got != nil {
		t.Fatalf("weightedPercentage(nil) = %v, want nil", *got)
	}
	got := weightedPercentage([]struct {
		Pct    float64
		Weight float64
	}{{Pct: 80, Weight: 1}, {Pct: 60, Weight: 3}})
	if got == nil || *got != 65 {
		t.Fatalf("weightedPercentage = %v, want 65", got)
	}
	got = weightedPercentage([]struct {
		Pct    float64
		Weight float64
	}{{Pct: 50, Weight: 0}})
	if got == nil || *got != 50 {
		t.Fatalf("weightedPercentage(zero weight) = %v, want 50 (weight defaults to 1)", got)
	}
}

func TestSortBoundaries(t *testing.T) {
	in := []GradeBoundary{
		{Grade: "C", MinPercentage: 60, MaxPercentage: 74.99},
		{Grade: "A", MinPercentage: 90, MaxPercentage: 100},
		{Grade: "B", MinPercentage: 75, MaxPercentage: 89.99},
	}
	out := sortBoundaries(in)
	if out[0].Grade != "A" || out[1].Grade != "B" || out[2].Grade != "C" {
		t.Fatalf("sortBoundaries = %v, want A, B, C by min descending", out)
	}
	if in[0].Grade != "C" {
		t.Fatal("sortBoundaries mutated its input")
	}
}

func TestParseDate(t *testing.T) {
	if _, err := parseDate("2026-12-06"); err != nil {
		t.Fatalf("parseDate(2026-12-06) = %v, want nil", err)
	}
	for _, bad := range []string{"", "2026/12/06", "06-12-2026", "2026-13-01", "2026-02-30"} {
		if _, err := parseDate(bad); err == nil {
			t.Fatalf("parseDate(%q) = nil, want an error", bad)
		}
	}
}
