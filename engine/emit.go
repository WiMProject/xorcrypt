package engine

import (
	"fmt"
	"strconv"
	"strings"
)

type EmitOptions struct {
	Indent string
}

func Emit(block *Block, opts EmitOptions) string {
	e := &emitter{indent: opts.Indent}
	e.block(block, 0)
	return e.b.String()
}

type emitter struct {
	b      strings.Builder
	indent string
}

func (e *emitter) nl(depth int) {
	e.b.WriteByte('\n')
	for i := 0; i < depth; i++ {
		e.b.WriteString(e.indent)
	}
}

func (e *emitter) block(b *Block, depth int) {
	for i, s := range b.Stmts {
		if i > 0 || depth > 0 {
			e.nl(depth)
		}
		e.stmt(s, depth)
	}
}

func (e *emitter) stmt(s Stmt, depth int) {
	switch x := s.(type) {
	case *LocalStmt:
		e.b.WriteString("local ")
		e.b.WriteString(strings.Join(x.Names, ","))
		if len(x.Values) > 0 {
			e.b.WriteByte('=')
			e.exprList(x.Values)
		}
	case *AssignStmt:
		e.exprList(x.Targets)
		e.b.WriteByte('=')
		e.exprList(x.Values)
	case *CompoundStmt:
		// Lowered before emission; fall back to a direct rewrite for plain names.
		e.stmt(lowerCompound(x), depth)
	case *CallStmt:
		e.expr(x.Call, 0)
	case *DoStmt:
		e.b.WriteString("do")
		e.block(x.Body, depth+1)
		e.nl(depth)
		e.b.WriteString("end")
	case *WhileStmt:
		e.b.WriteString("while ")
		e.expr(x.Cond, 0)
		e.b.WriteString(" do")
		e.block(x.Body, depth+1)
		e.nl(depth)
		e.b.WriteString("end")
	case *RepeatStmt:
		e.b.WriteString("repeat")
		e.block(x.Body, depth+1)
		e.nl(depth)
		e.b.WriteString("until ")
		e.expr(x.Cond, 0)
	case *IfStmt:
		for i, br := range x.Branches {
			if i == 0 {
				e.b.WriteString("if ")
			} else {
				e.b.WriteString("elseif ")
			}
			e.expr(br.Cond, 0)
			e.b.WriteString(" then")
			e.block(br.Body, depth+1)
			e.nl(depth)
		}
		if x.Else != nil {
			e.b.WriteString("else")
			e.block(x.Else, depth+1)
			e.nl(depth)
		}
		e.b.WriteString("end")
	case *NumForStmt:
		e.b.WriteString("for ")
		e.b.WriteString(x.Var)
		e.b.WriteByte('=')
		e.expr(x.Start, 0)
		e.b.WriteByte(',')
		e.expr(x.Limit, 0)
		if x.Step != nil {
			e.b.WriteByte(',')
			e.expr(x.Step, 0)
		}
		e.b.WriteString(" do")
		e.block(x.Body, depth+1)
		e.nl(depth)
		e.b.WriteString("end")
	case *GenForStmt:
		e.b.WriteString("for ")
		e.b.WriteString(strings.Join(x.Names, ","))
		e.b.WriteString(" in ")
		e.exprList(x.Exprs)
		e.b.WriteString(" do")
		e.block(x.Body, depth+1)
		e.nl(depth)
		e.b.WriteString("end")
	case *FuncDeclStmt:
		if x.IsLocal {
			e.b.WriteString("local function ")
			e.b.WriteString(x.Name)
			e.funcBody(x.Func, depth)
			return
		}
		// Method declarations keep "self" as an ordinary first parameter, so a
		// dot form is always used: `function t:m()` becomes `function t.m(self)`.
		if x.Method != "" {
			if canUseFuncSyntax(x.Target) {
				e.b.WriteString("function ")
				e.expr(x.Target, 0)
				e.b.WriteByte('.')
				e.b.WriteString(x.Method)
				e.funcBody(x.Func, depth)
				return
			}
			target := &IndexExpr{Line: x.Line, Obj: x.Target, Key: &StringExpr{Line: x.Line, Value: x.Method}}
			e.expr(target, 0)
			e.b.WriteByte('=')
			e.exprRaw(x.Func)
			return
		}
		if canUseFuncSyntax(x.Target) {
			e.b.WriteString("function ")
			e.expr(x.Target, 0)
			e.funcBody(x.Func, depth)
			return
		}
		// `function a[b]()` is not valid syntax; lower it to an assignment.
		e.expr(x.Target, 0)
		e.b.WriteByte('=')
		e.exprRaw(x.Func)
	case *ReturnStmt:
		e.b.WriteString("return")
		if len(x.Values) > 0 {
			e.b.WriteByte(' ')
			e.exprList(x.Values)
		}
	case *BreakStmt:
		e.b.WriteString("break")
	case *ContinueStmt:
		e.b.WriteString("continue")
	case *RawStmt:
		e.b.WriteString(x.Code)
	}
}

func lowerCompound(x *CompoundStmt) Stmt {
	if name, ok := x.Target.(*NameExpr); ok {
		return &AssignStmt{
			Line:    x.Line,
			Targets: []Expr{name},
			Values: []Expr{&BinExpr{
				Line: x.Line,
				Op:   x.Op,
				L:    &NameExpr{Line: name.Line, Name: name.Name},
				R:    x.Value,
			}},
		}
	}
	return &AssignStmt{
		Line:    x.Line,
		Targets: []Expr{x.Target},
		Values:  []Expr{&BinExpr{Line: x.Line, Op: x.Op, L: x.Target, R: x.Value}},
	}
}

func (e *emitter) funcBody(fn *FuncExpr, depth int) {
	e.b.WriteByte('(')
	for i, p := range fn.Params {
		if i > 0 {
			e.b.WriteByte(',')
		}
		e.b.WriteString(p)
	}
	if fn.Vararg {
		if len(fn.Params) > 0 {
			e.b.WriteByte(',')
		}
		e.b.WriteString("...")
	}
	e.b.WriteByte(')')
	e.block(fn.Body, depth+1)
	e.nl(depth)
	e.b.WriteString("end")
}

func (e *emitter) exprList(list []Expr) {
	for i, x := range list {
		if i > 0 {
			e.b.WriteByte(',')
		}
		e.expr(x, 0)
	}
}

func exprPrec(x Expr) int {
	switch v := x.(type) {
	case *BinExpr:
		return binPrec[v.Op].prec
	case *UnExpr:
		return 11
	}
	return 100
}

func (e *emitter) expr(x Expr, need int) {
	if exprPrec(x) < need {
		e.b.WriteByte('(')
		e.exprRaw(x)
		e.b.WriteByte(')')
		return
	}
	e.exprRaw(x)
}

func (e *emitter) exprRaw(x Expr) {
	switch v := x.(type) {
	case *NilExpr:
		e.b.WriteString("nil")
	case *BoolExpr:
		if v.Value {
			e.b.WriteString("true")
		} else {
			e.b.WriteString("false")
		}
	case *NumberExpr:
		e.b.WriteString(normalizeNumber(v.Raw))
	case *StringExpr:
		e.b.WriteString(quoteLua(v.Value))
	case *VarargExpr:
		e.b.WriteString("...")
	case *NameExpr:
		e.b.WriteString(v.Name)
	case *ParenExpr:
		e.b.WriteByte('(')
		e.expr(v.E, 0)
		e.b.WriteByte(')')
	case *IndexExpr:
		e.expr(v.Obj, 100)
		if v.Dot {
			if s, ok := v.Key.(*StringExpr); ok && isIdentifier(s.Value) {
				e.b.WriteByte('.')
				e.b.WriteString(s.Value)
				return
			}
		}
		e.b.WriteByte('[')
		e.expr(v.Key, 0)
		e.b.WriteByte(']')
	case *CallExpr:
		e.expr(v.Fn, 100)
		if v.Method != "" {
			e.b.WriteByte(':')
			e.b.WriteString(v.Method)
		}
		e.callArgs(v.Args)
	case *FuncExpr:
		e.b.WriteString("function")
		e.funcBody(v, 0)
	case *TableExpr:
		e.b.WriteByte('{')
		for i, f := range v.Fields {
			if i > 0 {
				e.b.WriteByte(',')
			}
			switch f.Kind {
			case FieldNamed:
				e.b.WriteString(f.Name)
				e.b.WriteByte('=')
			case FieldIndexed:
				e.b.WriteByte('[')
				e.expr(f.Key, 0)
				e.b.WriteString("]=")
			}
			e.expr(f.Value, 0)
		}
		e.b.WriteByte('}')
	case *UnExpr:
		if v.Op == "not" {
			e.b.WriteString("not ")
		} else {
			e.b.WriteString(v.Op)
			if v.Op == "-" {
				if inner, ok := v.E.(*UnExpr); ok && inner.Op == "-" {
					e.b.WriteByte(' ')
				}
			}
		}
		e.expr(v.E, 11)
	case *BinExpr:
		info := binPrec[v.Op]
		leftNeed := info.prec
		rightNeed := info.prec + 1
		if info.right {
			leftNeed = info.prec + 1
			rightNeed = info.prec
		}
		e.expr(v.L, leftNeed)
		// Always pad binary operators: `a--b` would open a Lua comment.
		e.b.WriteByte(' ')
		e.b.WriteString(v.Op)
		e.b.WriteByte(' ')
		e.expr(v.R, rightNeed)
	}
}

func (e *emitter) callArgs(args []Expr) {
	if len(args) == 1 {
		switch a := args[0].(type) {
		case *StringExpr:
			e.b.WriteString(quoteLua(a.Value))
			return
		case *TableExpr:
			e.exprRaw(a)
			return
		}
	}
	e.b.WriteByte('(')
	e.exprList(args)
	e.b.WriteByte(')')
}

func normalizeNumber(raw string) string {
	if !strings.Contains(raw, "_") {
		return raw
	}
	return strings.ReplaceAll(raw, "_", "")
}

func quoteLua(s string) string {
	double := 0
	single := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			double++
		case '\'':
			single++
		}
	}
	q := byte('"')
	if single < double {
		q = '\''
	}
	var b strings.Builder
	b.WriteByte(q)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == q || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString("\\n")
		case c == '\r':
			b.WriteString("\\r")
		case c == '\t':
			b.WriteString("\\t")
		case c < 32 || c == 127:
			b.WriteString(fmt.Sprintf("\\%03d", c))
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte(q)
	return b.String()
}

// canUseFuncSyntax reports whether `function <target>` is legal syntax for this
// declaration target.
func canUseFuncSyntax(target Expr) bool {
	switch v := target.(type) {
	case *NameExpr:
		return true
	case *IndexExpr:
		if !v.Dot {
			return false
		}
		s, ok := v.Key.(*StringExpr)
		return ok && isIdentifier(s.Value)
	}
	return false
}

func isIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			continue
		}
		if i > 0 && c >= '0' && c <= '9' {
			continue
		}
		return false
	}
	if keywords[s] {
		return false
	}
	return true
}

func formatNumber(v float64) string {
	if v == float64(int64(v)) && v >= -1e15 && v <= 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}
