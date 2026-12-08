package engine

// Rename rewrites every local declaration and reference to a generated,
// visually ambiguous identifier. Globals are left untouched.
func Rename(block *Block, namer *Namer) {
	r := &renamer{namer: namer}
	r.push()
	r.block(block)
	r.pop()
}

type renamer struct {
	namer  *Namer
	scopes []map[string]string
}

func (r *renamer) push() { r.scopes = append(r.scopes, map[string]string{}) }

func (r *renamer) pop() { r.scopes = r.scopes[:len(r.scopes)-1] }

func (r *renamer) declare(name string) string {
	fresh := r.namer.Fresh()
	r.scopes[len(r.scopes)-1][name] = fresh
	return fresh
}

func (r *renamer) lookup(name string) (string, bool) {
	for i := len(r.scopes) - 1; i >= 0; i-- {
		if fresh, ok := r.scopes[i][name]; ok {
			return fresh, true
		}
	}
	return "", false
}

func (r *renamer) block(b *Block) {
	if b == nil {
		return
	}
	for _, s := range b.Stmts {
		r.stmt(s)
	}
}

func (r *renamer) stmt(s Stmt) {
	switch x := s.(type) {
	case *LocalStmt:
		for _, v := range x.Values {
			r.expr(v)
		}
		for i, name := range x.Names {
			x.Names[i] = r.declare(name)
		}
	case *AssignStmt:
		for _, t := range x.Targets {
			r.expr(t)
		}
		for _, v := range x.Values {
			r.expr(v)
		}
	case *CompoundStmt:
		r.expr(x.Target)
		r.expr(x.Value)
	case *CallStmt:
		r.expr(x.Call)
	case *DoStmt:
		r.push()
		r.block(x.Body)
		r.pop()
	case *WhileStmt:
		r.expr(x.Cond)
		r.push()
		r.block(x.Body)
		r.pop()
	case *RepeatStmt:
		r.push()
		r.block(x.Body)
		r.expr(x.Cond)
		r.pop()
	case *IfStmt:
		for i := range x.Branches {
			r.expr(x.Branches[i].Cond)
			r.push()
			r.block(x.Branches[i].Body)
			r.pop()
		}
		if x.Else != nil {
			r.push()
			r.block(x.Else)
			r.pop()
		}
	case *NumForStmt:
		r.expr(x.Start)
		r.expr(x.Limit)
		if x.Step != nil {
			r.expr(x.Step)
		}
		r.push()
		x.Var = r.declare(x.Var)
		r.block(x.Body)
		r.pop()
	case *GenForStmt:
		for _, e := range x.Exprs {
			r.expr(e)
		}
		r.push()
		for i, name := range x.Names {
			x.Names[i] = r.declare(name)
		}
		r.block(x.Body)
		r.pop()
	case *FuncDeclStmt:
		if x.IsLocal {
			x.Name = r.declare(x.Name)
			x.Target = &NameExpr{Line: x.Line, Name: x.Name}
		} else {
			r.expr(x.Target)
		}
		r.funcExpr(x.Func)
	case *ReturnStmt:
		for _, v := range x.Values {
			r.expr(v)
		}
	}
}

func (r *renamer) funcExpr(fn *FuncExpr) {
	if fn == nil {
		return
	}
	r.push()
	for i, p := range fn.Params {
		fn.Params[i] = r.declare(p)
	}
	r.block(fn.Body)
	r.pop()
}

func (r *renamer) expr(e Expr) {
	switch v := e.(type) {
	case *NameExpr:
		if fresh, ok := r.lookup(v.Name); ok {
			v.Name = fresh
		}
	case *IndexExpr:
		r.expr(v.Obj)
		r.expr(v.Key)
	case *CallExpr:
		r.expr(v.Fn)
		for _, a := range v.Args {
			r.expr(a)
		}
	case *FuncExpr:
		r.funcExpr(v)
	case *TableExpr:
		for i := range v.Fields {
			if v.Fields[i].Key != nil {
				r.expr(v.Fields[i].Key)
			}
			r.expr(v.Fields[i].Value)
		}
	case *BinExpr:
		r.expr(v.L)
		r.expr(v.R)
	case *UnExpr:
		r.expr(v.E)
	case *ParenExpr:
		r.expr(v.E)
	}
}
