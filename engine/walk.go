package engine

// WalkBlock visits every statement and expression in a block, depth first.
func WalkBlock(b *Block, stmt func(Stmt), expr func(Expr)) {
	if b == nil {
		return
	}
	for _, s := range b.Stmts {
		if stmt != nil {
			stmt(s)
		}
		walkStmt(s, stmt, expr)
	}
}

func walkStmt(s Stmt, stmt func(Stmt), expr func(Expr)) {
	switch x := s.(type) {
	case *LocalStmt:
		walkExprs(x.Values, stmt, expr)
	case *AssignStmt:
		walkExprs(x.Targets, stmt, expr)
		walkExprs(x.Values, stmt, expr)
	case *CompoundStmt:
		walkExpr(x.Target, stmt, expr)
		walkExpr(x.Value, stmt, expr)
	case *CallStmt:
		walkExpr(x.Call, stmt, expr)
	case *DoStmt:
		WalkBlock(x.Body, stmt, expr)
	case *WhileStmt:
		walkExpr(x.Cond, stmt, expr)
		WalkBlock(x.Body, stmt, expr)
	case *RepeatStmt:
		WalkBlock(x.Body, stmt, expr)
		walkExpr(x.Cond, stmt, expr)
	case *IfStmt:
		for _, br := range x.Branches {
			walkExpr(br.Cond, stmt, expr)
			WalkBlock(br.Body, stmt, expr)
		}
		WalkBlock(x.Else, stmt, expr)
	case *NumForStmt:
		walkExpr(x.Start, stmt, expr)
		walkExpr(x.Limit, stmt, expr)
		if x.Step != nil {
			walkExpr(x.Step, stmt, expr)
		}
		WalkBlock(x.Body, stmt, expr)
	case *GenForStmt:
		walkExprs(x.Exprs, stmt, expr)
		WalkBlock(x.Body, stmt, expr)
	case *FuncDeclStmt:
		walkExpr(x.Target, stmt, expr)
		walkExpr(x.Func, stmt, expr)
	case *ReturnStmt:
		walkExprs(x.Values, stmt, expr)
	}
}

func walkExprs(list []Expr, stmt func(Stmt), expr func(Expr)) {
	for _, e := range list {
		walkExpr(e, stmt, expr)
	}
}

func walkExpr(e Expr, stmt func(Stmt), expr func(Expr)) {
	if e == nil {
		return
	}
	if expr != nil {
		expr(e)
	}
	switch v := e.(type) {
	case *IndexExpr:
		walkExpr(v.Obj, stmt, expr)
		walkExpr(v.Key, stmt, expr)
	case *CallExpr:
		walkExpr(v.Fn, stmt, expr)
		walkExprs(v.Args, stmt, expr)
	case *FuncExpr:
		WalkBlock(v.Body, stmt, expr)
	case *TableExpr:
		for _, f := range v.Fields {
			if f.Key != nil {
				walkExpr(f.Key, stmt, expr)
			}
			walkExpr(f.Value, stmt, expr)
		}
	case *BinExpr:
		walkExpr(v.L, stmt, expr)
		walkExpr(v.R, stmt, expr)
	case *UnExpr:
		walkExpr(v.E, stmt, expr)
	case *ParenExpr:
		walkExpr(v.E, stmt, expr)
	}
}
