package fixture

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Fatalf("Add(2, 3) = %d, want 5", got)
	}
}

func TestGrade(t *testing.T) {
	if got := Grade(95); got != "A" {
		t.Fatalf("Grade(95) = %q, want A", got)
	}
	if got := Grade(75); got != "B" {
		t.Fatalf("Grade(75) = %q, want B", got)
	}
}
