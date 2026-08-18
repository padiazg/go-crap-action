package fixture

// Add returns the sum of a and b.
func Add(a, b int) int {
	return a + b
}

// Grade maps a numeric score to a letter grade.
func Grade(n int) string {
	if n >= 90 {
		return "A"
	}
	if n >= 70 {
		return "B"
	}
	return "C"
}
