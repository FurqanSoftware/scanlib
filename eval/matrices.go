package eval

func init() {
	builtins["matrices.dimensions"] = builtin3(stringsParam, intParam, intParam, boolResult, matricesDimensions)

	Functions["matrices.dimensions"] = func(args ...interface{}) (interface{}, error) {
		if len(args) != 3 {
			return nil, ErrInvalidArgument{}
		}
		g, ok := args[0].([]string)
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		r, ok := toInt64(args[1])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		c, ok := toInt64(args[2])
		if !ok {
			return nil, ErrInvalidArgument{}
		}
		return matricesDimensions(g, r, c), nil
	}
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
