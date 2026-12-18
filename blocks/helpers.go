package blocks

// on returns class when cond is true, and "" otherwise. It mirrors the
// unexported helper in the root ui package so block templates can add state
// classes without importing internal code.
func on(cond bool, class string) string {
	if !cond {
		return ""
	}
	return class
}
