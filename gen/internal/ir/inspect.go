package ir

// Inspect calls fn with x and then with each expression inside it, parents
// before children. It doesn't go into the expressions inside a node for which
// fn returns false.
func Inspect(x Expr, fn func(Expr) bool) {
	if !fn(x) {
		return
	}
	switch x := x.(type) {
	case *Var:
		for _, i := range x.Indices {
			Inspect(i, fn)
		}
	case *Unary:
		Inspect(x.X, fn)
	case *Binary:
		Inspect(x.L, fn)
		Inspect(x.R, fn)
	case *Convert:
		Inspect(x.X, fn)
	case *Call:
		for _, a := range x.Args {
			Inspect(a, fn)
		}
	}
}

// ScannedFirst returns the names declared by body[i], which must be a *Decl,
// that the statements after it scan before anything reads them. Such a
// variable doesn't need its zero value. It looks no further than the
// declarations and the scan, scanln and eol statements that directly follow.
func ScannedFirst(body []Stmt, i int) map[string]bool {
	declared := map[string]bool{}
	for _, name := range body[i].(*Decl).Names {
		declared[name] = true
	}

	scanned := map[string]bool{}
	read := map[string]bool{}
	reads := func(xs []Expr) {
		for _, x := range xs {
			Inspect(x, func(x Expr) bool {
				if v, ok := x.(*Var); ok {
					read[v.Name] = true
				}
				return true
			})
		}
	}
	for _, s := range body[i+1:] {
		var targets []Target
		switch s := s.(type) {
		case *Scan:
			targets = s.Targets
		case *Scanln:
			targets = s.Targets
		case *Decl:
			reads(s.Lengths)
			continue
		case *EOL:
			continue
		default:
			return scanned
		}
		for _, t := range targets {
			reads(t.Indices)
			if len(t.Indices) > 0 {
				read[t.Name] = true
				continue
			}
			if declared[t.Name] && !read[t.Name] {
				scanned[t.Name] = true
			}
		}
	}
	return scanned
}
