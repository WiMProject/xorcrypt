package engine

import (
	"math/rand"
)

var confusables = []byte("Il1iO0o")

type Namer struct {
	rnd  *rand.Rand
	used map[string]bool
}

func NewNamer(rnd *rand.Rand, reserved map[string]bool) *Namer {
	if reserved == nil {
		reserved = map[string]bool{}
	}
	n := &Namer{rnd: rnd, used: reserved}
	for k := range keywords {
		n.used[k] = true
	}
	return n
}

// Fresh returns an unused identifier built from visually ambiguous characters.
func (n *Namer) Fresh() string {
	for {
		size := 2 + n.rnd.Intn(4)
		buf := make([]byte, size+1)
		buf[0] = '_'
		for i := 1; i <= size; i++ {
			buf[i] = confusables[n.rnd.Intn(len(confusables))]
		}
		name := string(buf)
		if !n.used[name] {
			n.used[name] = true
			return name
		}
	}
}

// Reserve marks a name as taken.
func (n *Namer) Reserve(name string) { n.used[name] = true }

func collectIdentifiers(b *Block) map[string]bool {
	set := map[string]bool{}
	var walkBlock func(*Block)
	var walkExpr func(Expr)

	walkExpr = func(e Expr) {
		switch v := e.(type) {
		case *NameExpr:
			set[v.Name] = true
		case *IndexExpr:
			walkExpr(v.Obj)
			walkExpr(v.Key)
		case *CallExpr:
			walkExpr(v.Fn)
			for _, a := range v.Args {
				walkExpr(a)
			}
		case *FuncExpr:
			for _, p := range v.Params {
				set[p] = true
			}
			walkBlock(v.Body)
		case *TableExpr:
			for _, f := range v.Fields {
				if f.Key != nil {
					walkExpr(f.Key)
				}
				walkExpr(f.Value)
			}
		case *BinExpr:
			walkExpr(v.L)
			walkExpr(v.R)
		case *UnExpr:
			walkExpr(v.E)
		case *ParenExpr:
			walkExpr(v.E)
		}
	}

	walkBlock = func(b *Block) {
		if b == nil {
			return
		}
		for _, s := range b.Stmts {
			switch x := s.(type) {
			case *LocalStmt:
				for _, n := range x.Names {
					set[n] = true
				}
				for _, v := range x.Values {
					walkExpr(v)
				}
			case *AssignStmt:
				for _, t := range x.Targets {
					walkExpr(t)
				}
				for _, v := range x.Values {
					walkExpr(v)
				}
			case *CompoundStmt:
				walkExpr(x.Target)
				walkExpr(x.Value)
			case *CallStmt:
				walkExpr(x.Call)
			case *DoStmt:
				walkBlock(x.Body)
			case *WhileStmt:
				walkExpr(x.Cond)
				walkBlock(x.Body)
			case *RepeatStmt:
				walkBlock(x.Body)
				walkExpr(x.Cond)
			case *IfStmt:
				for _, br := range x.Branches {
					walkExpr(br.Cond)
					walkBlock(br.Body)
				}
				walkBlock(x.Else)
			case *NumForStmt:
				set[x.Var] = true
				walkExpr(x.Start)
				walkExpr(x.Limit)
				if x.Step != nil {
					walkExpr(x.Step)
				}
				walkBlock(x.Body)
			case *GenForStmt:
				for _, n := range x.Names {
					set[n] = true
				}
				for _, e := range x.Exprs {
					walkExpr(e)
				}
				walkBlock(x.Body)
			case *FuncDeclStmt:
				if x.IsLocal {
					set[x.Name] = true
				}
				walkExpr(x.Target)
				walkExpr(x.Func)
			case *ReturnStmt:
				for _, v := range x.Values {
					walkExpr(v)
				}
			}
		}
	}

	walkBlock(b)
	return set
}
