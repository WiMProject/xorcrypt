package engine

import (
	"fmt"
	"math/rand"
)

// FlattenAll rewrites eligible blocks into state-machine dispatchers. Blocks
// containing break/continue or prebuilt source are skipped. Returns the number
// of blocks flattened.
func FlattenAll(root *Block, rnd *rand.Rand, namer *Namer, minStmts int) int {
	count := 0

	var visit func(*Block)
	visit = func(b *Block) {
		if b == nil {
			return
		}
		for _, s := range b.Stmts {
			switch x := s.(type) {
			case *DoStmt:
				visit(x.Body)
			case *WhileStmt:
				visit(x.Body)
			case *RepeatStmt:
				visit(x.Body)
			case *IfStmt:
				for i := range x.Branches {
					visit(x.Branches[i].Body)
				}
				visit(x.Else)
			case *NumForStmt:
				visit(x.Body)
			case *GenForStmt:
				visit(x.Body)
			case *FuncDeclStmt:
				visit(x.Func.Body)
			case *LocalStmt:
				for _, v := range x.Values {
					if fn, ok := v.(*FuncExpr); ok {
						visit(fn.Body)
					}
				}
			case *AssignStmt:
				for _, v := range x.Values {
					if fn, ok := v.(*FuncExpr); ok {
						visit(fn.Body)
					}
				}
			case *CallStmt:
				walkExpr(x.Call, nil, func(e Expr) {
					if fn, ok := e.(*FuncExpr); ok {
						visit(fn.Body)
					}
				})
			}
		}
		if tryFlatten(b, rnd, namer, minStmts) {
			count++
		}
	}

	visit(root)
	return count
}

// ownStmts walks statements that belong to this block's own flattening unit.
// It stops at loops and function bodies, which stay intact.
func ownStmts(b *Block, fn func(Stmt)) {
	if b == nil {
		return
	}
	for _, s := range b.Stmts {
		fn(s)
		switch x := s.(type) {
		case *DoStmt:
			ownStmts(x.Body, fn)
		case *IfStmt:
			for i := range x.Branches {
				ownStmts(x.Branches[i].Body, fn)
			}
			ownStmts(x.Else, fn)
		}
	}
}

func flattenSafe(b *Block) bool {
	safe := true
	ownStmts(b, func(s Stmt) {
		if !safe {
			return
		}
		switch x := s.(type) {
		case *RawStmt, *BreakStmt, *ContinueStmt:
			safe = false
		case *LocalStmt:
			self := map[string]bool{}
			for _, n := range x.Names {
				self[n] = true
			}
			for _, v := range x.Values {
				if refsAny(v, self) {
					safe = false
					return
				}
			}
		case *ReturnStmt:
			// A return ends its state; the unreachable tail is simply never
			// entered. No jump is emitted after it.
		}
	})
	return safe
}

func refsAny(e Expr, set map[string]bool) bool {
	found := false
	walkExpr(e, nil, func(x Expr) {
		if n, ok := x.(*NameExpr); ok && set[n.Name] {
			found = true
		}
	})
	return found
}

func countOwn(b *Block) int {
	n := 0
	ownStmts(b, func(Stmt) { n++ })
	return n
}

// collectHoisted gathers every local declared in this flattening unit. It
// reports false when a name is declared more than once, because hoisting would
// merge two distinct scopes and change behaviour.
func collectHoisted(b *Block) ([]string, bool) {
	seen := map[string]bool{}
	var out []string
	unique := true
	add := func(n string) {
		if seen[n] {
			unique = false
			return
		}
		seen[n] = true
		out = append(out, n)
	}
	ownStmts(b, func(s Stmt) {
		switch x := s.(type) {
		case *LocalStmt:
			for _, n := range x.Names {
				add(n)
			}
		case *FuncDeclStmt:
			if x.IsLocal {
				add(x.Name)
			}
		}
	})
	return out, unique
}

type flattener struct {
	rnd      *rand.Rand
	stateVar string
	bodies   []*Block
	ids      []int
	jumps    []*AssignStmt
	targets  []int
}

func (f *flattener) newState(stmts ...Stmt) int {
	f.bodies = append(f.bodies, &Block{Stmts: stmts})
	f.ids = append(f.ids, 0)
	return len(f.bodies) - 1
}

// jump records a pending branch. Targets are indices into bodies; the concrete
// state identifiers are only assigned once every state exists.
func (f *flattener) jump(to int) Stmt {
	if to < 0 {
		return &BreakStmt{}
	}
	assign := &AssignStmt{
		Targets: []Expr{&NameExpr{Name: f.stateVar}},
		Values:  []Expr{&NumberExpr{Raw: "0"}},
	}
	f.jumps = append(f.jumps, assign)
	f.targets = append(f.targets, to)
	return assign
}

func (f *flattener) compileBlock(b *Block, next int) int {
	entry := next
	for i := len(b.Stmts) - 1; i >= 0; i-- {
		entry = f.compileStmt(b.Stmts[i], entry)
	}
	return entry
}

func (f *flattener) compileStmt(s Stmt, next int) int {
	switch x := s.(type) {
	case *ReturnStmt:
		return f.newState(x)
	case *DoStmt:
		return f.compileBlock(x.Body, next)
	case *LocalStmt:
		if len(x.Values) == 0 {
			return next
		}
		assign := &AssignStmt{Line: x.Line, Values: x.Values}
		for _, n := range x.Names {
			assign.Targets = append(assign.Targets, &NameExpr{Line: x.Line, Name: n})
		}
		return f.newState(assign, f.jump(next))
	case *FuncDeclStmt:
		if x.IsLocal {
			assign := &AssignStmt{
				Line:    x.Line,
				Targets: []Expr{&NameExpr{Line: x.Line, Name: x.Name}},
				Values:  []Expr{x.Func},
			}
			return f.newState(assign, f.jump(next))
		}
		return f.newState(x, f.jump(next))
	case *IfStmt:
		entries := make([]int, len(x.Branches))
		for i := range x.Branches {
			entries[i] = f.compileBlock(x.Branches[i].Body, next)
		}
		elseEntry := next
		if x.Else != nil {
			elseEntry = f.compileBlock(x.Else, next)
		}
		dispatch := &IfStmt{Line: x.Line}
		for i := range x.Branches {
			dispatch.Branches = append(dispatch.Branches, IfBranch{
				Cond: x.Branches[i].Cond,
				Body: &Block{Stmts: []Stmt{f.jump(entries[i])}},
			})
		}
		dispatch.Else = &Block{Stmts: []Stmt{f.jump(elseEntry)}}
		return f.newState(dispatch)
	}
	return f.newState(s, f.jump(next))
}

func tryFlatten(b *Block, rnd *rand.Rand, namer *Namer, minStmts int) bool {
	if !flattenSafe(b) {
		return false
	}
	if countOwn(b) < minStmts {
		return false
	}
	hoisted, unique := collectHoisted(b)
	if !unique {
		return false
	}
	if len(hoisted) > 190 {
		return false
	}

	stateVar := namer.Fresh()
	f := &flattener{rnd: rnd, stateVar: stateVar}
	entry := f.compileBlock(b, -1)
	if entry < 0 || len(f.bodies) < 2 {
		return false
	}

	// Assign each state an unpredictable identifier.
	pool := rnd.Perm(len(f.bodies))
	for i := range f.bodies {
		f.ids[i] = 100 + pool[i]*7 + rnd.Intn(6)
	}
	for i, assign := range f.jumps {
		assign.Values[0] = &NumberExpr{Raw: fmt.Sprintf("%d", f.ids[f.targets[i]])}
	}

	var out []Stmt
	if len(hoisted) > 0 {
		out = append(out, &LocalStmt{Names: hoisted})
	}
	out = append(out, &LocalStmt{
		Names:  []string{stateVar},
		Values: []Expr{&NumberExpr{Raw: fmt.Sprintf("%d", f.ids[entry])}},
	})

	order := rnd.Perm(len(f.bodies))
	dispatch := &IfStmt{}
	for _, idx := range order {
		dispatch.Branches = append(dispatch.Branches, IfBranch{
			Cond: &BinExpr{
				Op: "==",
				L:  &NameExpr{Name: stateVar},
				R:  &NumberExpr{Raw: fmt.Sprintf("%d", f.ids[idx])},
			},
			Body: f.bodies[idx],
		})
	}
	dispatch.Else = &Block{Stmts: []Stmt{&BreakStmt{}}}

	out = append(out, &WhileStmt{
		Cond: &BoolExpr{Value: true},
		Body: &Block{Stmts: []Stmt{dispatch}},
	})

	b.Stmts = out
	return true
}
