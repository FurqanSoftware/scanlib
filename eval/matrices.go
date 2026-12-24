package eval

func init() {
	builtins["matrices.dimensions"] = builtin3(stringsParam, intParam, intParam, boolResult, matricesDimensions)

}

// matricesDimensions returns true if the string array g has exactly r
// elements, each of length c.
func matricesDimensions(g []string, r, c int64) bool {
	if int64(len(g)) != r {
		return false
	}
	for _, row := range g {
		if int64(len(row)) != c {
			return false
		}
	}
	return true
}
