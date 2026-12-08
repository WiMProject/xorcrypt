package engine

import (
	"math/rand"
)

// aliasableGlobals are names that are safe to capture into a local once at the
// top of the chunk. Anything not listed here is left alone, and any name that
// is ever written to is skipped regardless.
var aliasableGlobals = map[string]bool{
	"print": true, "warn": true, "error": true, "assert": true,
	"pcall": true, "xpcall": true, "select": true,
	"tonumber": true, "tostring": true, "type": true, "typeof": true,
	"next": true, "pairs": true, "ipairs": true,
	"rawget": true, "rawset": true, "rawequal": true, "rawlen": true,
	"setmetatable": true, "getmetatable": true, "unpack": true,
	"table": true, "string": true, "math": true, "os": true, "io": true,
	"coroutine": true, "debug": true, "utf8": true, "bit32": true,
	"buffer": true, "vector": true,
	"task": true, "wait": true, "spawn": true, "delay": true,
	"tick": true, "time": true, "elapsedTime": true,
	"workspace": true, "game": true, "script": true,
	"Instance": true, "Enum": true,
	"Vector2": true, "Vector3": true, "CFrame": true, "Color3": true,
	"BrickColor": true, "UDim": true, "UDim2": true, "Ray": true,
	"Region3": true, "Rect": true, "NumberRange": true,
	"NumberSequence": true, "ColorSequence": true, "TweenInfo": true,
	"Random": true, "DateTime": true, "Font": true,
	"PhysicalProperties": true, "shared": true, "require": true,
	"loadstring": true, "load": true, "getfenv": true, "setfenv": true,
	"collectgarbage": true, "newproxy": true, "gcinfo": true,
	"settings": true, "UserSettings": true,
}

type globalUse struct {
	declared bool
	written  bool
	reads    int
}

// AliasGlobals hoists frequently used globals into locals and rewrites every
// reference. Returns the number of aliases installed.
func AliasGlobals(b *Block, rnd *rand.Rand, reserved map[string]bool) int {
	uses := map[string]*globalUse{}
	get := func(name string) *globalUse {
		u, ok := uses[name]
		if !ok {
			u = &globalUse{}
			uses[name] = u
		}
		return u
	}

	var scan func(*Block)
	var scanExpr func(Expr)

	scanExpr = func(e Expr) {
		if e == nil {
			return
		}
		switch v := e.(type) {
		case *NameExpr:
			get(v.Name).reads++
		case *IndexExpr:
			scanExpr(v.Obj)
			scanExpr(v.Key)
		case *CallExpr:
			scanExpr(v.Fn)
			for _, a := range v.Args {
				scanExpr(a)
			}
		case *FuncExpr:
			for _, p := range v.Params {
				get(p).declared = true
			}
			scan(v.Body)
		case *TableExpr:
			for _, f := range v.Fields {
				if f.Key != nil {
					scanExpr(f.Key)
				}
				scanExpr(f.Value)
			}
		case *BinExpr:
			scanExpr(v.L)
			scanExpr(v.R)
		case *UnExpr:
			scanExpr(v.E)
		case *ParenExpr:
			scanExpr(v.E)
		}
	}

	scan = func(block *Block) {
		if block == nil {
			return
		}
		for _, s := range block.Stmts {
			switch x := s.(type) {
			case *LocalStmt:
				for _, n := range x.Names {
					get(n).declared = true
				}
				for _, v := range x.Values {
					scanExpr(v)
				}
			case *AssignStmt:
				for _, t := range x.Targets {
					if n, ok := t.(*NameExpr); ok {
						get(n.Name).written = true
					} else {
						scanExpr(t)
					}
				}
				for _, v := range x.Values {
					scanExpr(v)
				}
			case *CompoundStmt:
				if n, ok := x.Target.(*NameExpr); ok {
					get(n.Name).written = true
					get(n.Name).reads++
				} else {
					scanExpr(x.Target)
				}
				scanExpr(x.Value)
			case *CallStmt:
				scanExpr(x.Call)
			case *DoStmt:
				scan(x.Body)
			case *WhileStmt:
				scanExpr(x.Cond)
				scan(x.Body)
			case *RepeatStmt:
				scan(x.Body)
				scanExpr(x.Cond)
			case *IfStmt:
				for i := range x.Branches {
					scanExpr(x.Branches[i].Cond)
					scan(x.Branches[i].Body)
				}
				scan(x.Else)
			case *NumForStmt:
				scanExpr(x.Start)
				scanExpr(x.Limit)
				if x.Step != nil {
					scanExpr(x.Step)
				}
				get(x.Var).declared = true
				scan(x.Body)
			case *GenForStmt:
				for _, e := range x.Exprs {
					scanExpr(e)
				}
				for _, n := range x.Names {
					get(n).declared = true
				}
				scan(x.Body)
			case *FuncDeclStmt:
				if x.IsLocal {
					get(x.Name).declared = true
				} else if n, ok := x.Target.(*NameExpr); ok {
					get(n.Name).written = true
				} else {
					scanExpr(x.Target)
				}
				scanExpr(x.Func)
			case *ReturnStmt:
				for _, v := range x.Values {
					scanExpr(v)
				}
			}
		}
	}
	scan(b)

	var candidates []string
	for name, u := range uses {
		if u.declared || u.written || u.reads <= 0 {
			continue
		}
		if !aliasableGlobals[name] {
			continue
		}
		candidates = append(candidates, name)
	}
	if len(candidates) == 0 {
		return 0
	}
	if len(candidates) > 48 {
		rnd.Shuffle(len(candidates), func(i, j int) {
			candidates[i], candidates[j] = candidates[j], candidates[i]
		})
		candidates = candidates[:48]
	}

	namer := NewNamer(rnd, reserved)
	alias := make(map[string]string, len(candidates))
	names := make([]string, 0, len(candidates))
	values := make([]Expr, 0, len(candidates))
	for _, g := range candidates {
		fresh := namer.Fresh()
		alias[g] = fresh
		names = append(names, fresh)
		values = append(values, &NameExpr{Name: g})
		reserved[fresh] = true
	}

	rewriteBlock(b, func(e Expr) Expr {
		n, ok := e.(*NameExpr)
		if !ok {
			return e
		}
		if fresh, ok := alias[n.Name]; ok {
			return &NameExpr{Line: n.Line, Name: fresh}
		}
		return e
	})

	b.Stmts = append([]Stmt{&LocalStmt{Names: names, Values: values}}, b.Stmts...)
	return len(candidates)
}
