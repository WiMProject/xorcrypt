package engine

// rewriteExpr applies fn bottom-up and rebuilds expression children in place.
func rewriteExpr(e Expr, fn func(Expr) Expr) Expr {
	if e == nil {
		return nil
	}
	switch v := e.(type) {
	case *IndexExpr:
		v.Obj = rewriteExpr(v.Obj, fn)
		v.Key = rewriteExpr(v.Key, fn)
	case *CallExpr:
		v.Fn = rewriteExpr(v.Fn, fn)
		for i := range v.Args {
			v.Args[i] = rewriteExpr(v.Args[i], fn)
		}
	case *FuncExpr:
		rewriteBlock(v.Body, fn)
	case *TableExpr:
		for i := range v.Fields {
			if v.Fields[i].Key != nil {
				v.Fields[i].Key = rewriteExpr(v.Fields[i].Key, fn)
			}
			v.Fields[i].Value = rewriteExpr(v.Fields[i].Value, fn)
		}
	case *BinExpr:
		v.L = rewriteExpr(v.L, fn)
		v.R = rewriteExpr(v.R, fn)
	case *UnExpr:
		v.E = rewriteExpr(v.E, fn)
	case *ParenExpr:
		v.E = rewriteExpr(v.E, fn)
	}
	return fn(e)
}

func rewriteBlock(b *Block, fn func(Expr) Expr) {
	if b == nil {
		return
	}
	for _, s := range b.Stmts {
		rewriteStmt(s, fn)
	}
}

func rewriteStmt(s Stmt, fn func(Expr) Expr) {
	switch x := s.(type) {
	case *LocalStmt:
		for i := range x.Values {
			x.Values[i] = rewriteExpr(x.Values[i], fn)
		}
	case *AssignStmt:
		for i := range x.Targets {
			x.Targets[i] = rewriteExpr(x.Targets[i], fn)
		}
		for i := range x.Values {
			x.Values[i] = rewriteExpr(x.Values[i], fn)
		}
	case *CompoundStmt:
		x.Target = rewriteExpr(x.Target, fn)
		x.Value = rewriteExpr(x.Value, fn)
	case *CallStmt:
		if call, ok := rewriteExpr(x.Call, fn).(*CallExpr); ok {
			x.Call = call
		}
	case *DoStmt:
		rewriteBlock(x.Body, fn)
	case *WhileStmt:
		x.Cond = rewriteExpr(x.Cond, fn)
		rewriteBlock(x.Body, fn)
	case *RepeatStmt:
		rewriteBlock(x.Body, fn)
		x.Cond = rewriteExpr(x.Cond, fn)
	case *IfStmt:
		for i := range x.Branches {
			x.Branches[i].Cond = rewriteExpr(x.Branches[i].Cond, fn)
			rewriteBlock(x.Branches[i].Body, fn)
		}
		rewriteBlock(x.Else, fn)
	case *NumForStmt:
		x.Start = rewriteExpr(x.Start, fn)
		x.Limit = rewriteExpr(x.Limit, fn)
		if x.Step != nil {
			x.Step = rewriteExpr(x.Step, fn)
		}
		rewriteBlock(x.Body, fn)
	case *GenForStmt:
		for i := range x.Exprs {
			x.Exprs[i] = rewriteExpr(x.Exprs[i], fn)
		}
		rewriteBlock(x.Body, fn)
	case *FuncDeclStmt:
		x.Target = rewriteExpr(x.Target, fn)
		if fnExpr, ok := rewriteExpr(x.Func, fn).(*FuncExpr); ok {
			x.Func = fnExpr
		}
	case *ReturnStmt:
		for i := range x.Values {
			x.Values[i] = rewriteExpr(x.Values[i], fn)
		}
	}
}
