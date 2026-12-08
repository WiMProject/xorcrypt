package engine

import (
	"fmt"
	"math/rand"
)

// InjectNoise adds opaque branches and unreachable code to every block.
func InjectNoise(b *Block, rnd *rand.Rand, reserved map[string]bool, strength int) int {
	if strength < 1 {
		strength = 1
	}
	namer := NewNamer(rnd, reserved)
	injected := 0

	var process func(*Block)
	process = func(block *Block) {
		if block == nil {
			return
		}
		for _, s := range block.Stmts {
			switch x := s.(type) {
			case *DoStmt:
				process(x.Body)
			case *WhileStmt:
				process(x.Body)
			case *RepeatStmt:
				process(x.Body)
			case *IfStmt:
				for i := range x.Branches {
					process(x.Branches[i].Body)
				}
				process(x.Else)
			case *NumForStmt:
				process(x.Body)
			case *GenForStmt:
				process(x.Body)
			case *FuncDeclStmt:
				process(x.Func.Body)
			case *LocalStmt:
				for _, v := range x.Values {
					if fn, ok := v.(*FuncExpr); ok {
						process(fn.Body)
					}
				}
			case *AssignStmt:
				for _, v := range x.Values {
					if fn, ok := v.(*FuncExpr); ok {
						process(fn.Body)
					}
				}
			}
		}

		var out []Stmt
		for _, s := range block.Stmts {
			if rnd.Intn(100) < 35*strength {
				out = append(out, noiseBlock(rnd, namer)...)
			}
			if rnd.Intn(100) < 18*strength {
				if wrapped, ok := wrapOpaque(s, rnd, namer); ok {
					out = append(out, wrapped...)
					injected++
					continue
				}
			}
			out = append(out, s)
		}
		block.Stmts = out
	}

	process(b)
	for _, n := range []string{} {
		_ = n
	}
	return injected
}

func noiseBlock(rnd *rand.Rand, namer *Namer) []Stmt {
	temp := namer.Fresh()
	value := rnd.Intn(500) + 1
	decl := &LocalStmt{
		Names:  []string{temp},
		Values: []Expr{&NumberExpr{Raw: fmt.Sprintf("%d", value)}},
	}
	cond := &BinExpr{
		Op: "==",
		L: &BinExpr{
			Op: "%",
			L: &BinExpr{
				Op: "*",
				L:  &NameExpr{Name: temp},
				R:  &BinExpr{Op: "+", L: &NameExpr{Name: temp}, R: &NumberExpr{Raw: "1"}},
			},
			R: &NumberExpr{Raw: "2"},
		},
		R: &NumberExpr{Raw: "1"},
	}
	junk := &Block{Stmts: []Stmt{
		&AssignStmt{
			Targets: []Expr{&NameExpr{Name: temp}},
			Values: []Expr{&BinExpr{
				Op: "+",
				L:  &NameExpr{Name: temp},
				R:  &NumberExpr{Raw: fmt.Sprintf("%d", rnd.Intn(900)+100)},
			}},
		},
	}}
	return []Stmt{decl, &IfStmt{Branches: []IfBranch{{Cond: cond, Body: junk}}}}
}

func wrapOpaque(s Stmt, rnd *rand.Rand, namer *Namer) ([]Stmt, bool) {
	switch s.(type) {
	case *LocalStmt, *ReturnStmt, *FuncDeclStmt, *RawStmt, *BreakStmt, *ContinueStmt:
		return nil, false
	}
	temp := namer.Fresh()
	value := rnd.Intn(500) + 1
	decl := &LocalStmt{
		Names:  []string{temp},
		Values: []Expr{&NumberExpr{Raw: fmt.Sprintf("%d", value)}},
	}
	cond := &BinExpr{
		Op: "==",
		L: &BinExpr{
			Op: "%",
			L: &BinExpr{
				Op: "*",
				L:  &NameExpr{Name: temp},
				R:  &BinExpr{Op: "+", L: &NameExpr{Name: temp}, R: &NumberExpr{Raw: "1"}},
			},
			R: &NumberExpr{Raw: "2"},
		},
		R: &NumberExpr{Raw: "0"},
	}
	wrapped := &IfStmt{Branches: []IfBranch{{Cond: cond, Body: &Block{Stmts: []Stmt{s}}}}}
	return []Stmt{decl, wrapped}, true
}

// InjectDeadFunctions appends a few never-called helper functions.
func InjectDeadFunctions(b *Block, rnd *rand.Rand, reserved map[string]bool, count int) int {
	namer := NewNamer(rnd, reserved)
	for i := 0; i < count; i++ {
		name := namer.Fresh()
		a := namer.Fresh()
		c := namer.Fresh()
		k := rnd.Intn(7) + 2
		body := &Block{Stmts: []Stmt{
			&LocalStmt{
				Names: []string{c},
				Values: []Expr{&BinExpr{
					Op: "+",
					L:  &BinExpr{Op: "*", L: &NameExpr{Name: a}, R: &NumberExpr{Raw: fmt.Sprintf("%d", k)}},
					R:  &NameExpr{Name: a},
				}},
			},
			&IfStmt{
				Branches: []IfBranch{{
					Cond: &BinExpr{Op: ">", L: &NameExpr{Name: c}, R: &NumberExpr{Raw: fmt.Sprintf("%d", k)}},
					Body: &Block{Stmts: []Stmt{&ReturnStmt{Values: []Expr{&NameExpr{Name: c}}}}},
				}},
			},
			&ReturnStmt{Values: []Expr{&BinExpr{Op: "-", L: &NameExpr{Name: a}, R: &NumberExpr{Raw: fmt.Sprintf("%d", k)}}}},
		}}
		b.Stmts = append(b.Stmts, &FuncDeclStmt{
			IsLocal: true,
			Name:    name,
			Target:  &NameExpr{Name: name},
			Func:    &FuncExpr{Params: []string{a}, Body: body},
		})
	}
	return count
}
