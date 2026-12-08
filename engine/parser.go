package engine

import "fmt"

type parser struct {
	toks []Token
	pos  int
}

func Parse(src string) (*Block, error) {
	toks, err := Lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	block, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	if !p.eof() {
		return nil, p.errorf("unexpected %s", p.cur().desc())
	}
	return block, nil
}

func (p *parser) cur() Token { return p.toks[p.pos] }

func (p *parser) peek(n int) Token {
	if p.pos+n >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[p.pos+n]
}

func (p *parser) eof() bool { return p.cur().Kind == TokEOF }

func (p *parser) at(text string) bool { return p.cur().Text == text }

func (p *parser) accept(text string) bool {
	if p.at(text) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) expect(text string) (Token, error) {
	if !p.at(text) {
		return Token{}, p.errorf("expected '%s' but found %s", text, p.cur().desc())
	}
	t := p.cur()
	p.pos++
	return t, nil
}

func (p *parser) expectName() (string, error) {
	if p.cur().Kind != TokName {
		return "", p.errorf("expected a name but found %s", p.cur().desc())
	}
	t := p.cur()
	p.pos++
	return t.Text, nil
}

func (p *parser) errorf(format string, args ...any) error {
	return fmt.Errorf("line %d: %s", p.cur().Line, fmt.Sprintf(format, args...))
}

func (p *parser) skipBracket(open, close string) {
	depth := 0
	for !p.eof() {
		switch p.cur().Text {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				p.pos++
				return
			}
		}
		p.pos++
	}
}

var binPrec = map[string]struct {
	prec  int
	right bool
}{
	"or": {1, false}, "and": {2, false},
	"<": {3, false}, ">": {3, false}, "<=": {3, false}, ">=": {3, false}, "~=": {3, false}, "==": {3, false},
	"|": {4, false}, "~": {5, false}, "&": {6, false}, "<<": {7, false}, ">>": {7, false},
	"..": {8, true}, "+": {9, false}, "-": {9, false},
	"*": {10, false}, "/": {10, false}, "//": {10, false}, "%": {10, false},
	"^": {12, true},
}

func (p *parser) parseBlock(terminators ...string) (*Block, error) {
	b := &Block{}
	for !p.eof() {
		stop := false
		for _, t := range terminators {
			if p.at(t) {
				stop = true
				break
			}
		}
		if stop {
			break
		}
		s, err := p.statement()
		if err != nil {
			return nil, err
		}
		if s != nil {
			b.Stmts = append(b.Stmts, s)
		}
	}
	return b, nil
}

func (p *parser) statement() (Stmt, error) {
	t := p.cur()

	if t.Kind == TokOp {
		switch t.Text {
		case ";":
			p.pos++
			return nil, nil
		case "::":
			// label definition (Lua 5.2); skip
			p.pos++
			if _, err := p.expectName(); err != nil {
				return nil, err
			}
			_, err := p.expect("::")
			return nil, err
		}
	}

	if t.Kind == TokKeyword {
		switch t.Text {
		case "local":
			return p.localStmt()
		case "function":
			return p.funcDecl()
		case "if":
			return p.ifStmt()
		case "while":
			return p.whileStmt()
		case "repeat":
			return p.repeatStmt()
		case "for":
			return p.forStmt()
		case "do":
			p.pos++
			body, err := p.parseBlock("end")
			if err != nil {
				return nil, err
			}
			if _, err := p.expect("end"); err != nil {
				return nil, err
			}
			return &DoStmt{Line: t.Line, Body: body}, nil
		case "return":
			return p.returnStmt()
		case "break":
			p.pos++
			return &BreakStmt{Line: t.Line}, nil
		case "goto":
			p.pos++
			if p.cur().Kind == TokName {
				p.pos++
			}
			return nil, nil
		}
	}

	if t.Kind == TokName {
		if t.Text == "continue" && p.continueAtStatement() {
			p.pos++
			return &ContinueStmt{Line: t.Line}, nil
		}
		if (t.Text == "type" || t.Text == "export") && p.looksLikeTypeAlias() {
			p.skipTypeAlias()
			return nil, nil
		}
	}

	return p.exprStmt()
}

func (p *parser) continueAtStatement() bool {
	next := p.peek(1)
	if next.Kind == TokEOF {
		return true
	}
	switch next.Text {
	case "end", "else", "elseif", "until", ";":
		return true
	}
	return next.Line > p.cur().Line
}

func (p *parser) looksLikeTypeAlias() bool {
	if p.at("export") {
		return p.peek(1).Text == "type" && p.peek(2).Kind == TokName
	}
	if p.peek(1).Kind != TokName {
		return false
	}
	switch p.peek(2).Text {
	case "=", "<":
		return true
	}
	return false
}

func (p *parser) skipTypeAlias() {
	if p.at("export") {
		p.pos++
	}
	if p.at("type") {
		p.pos++
	}
	depth := 0
	prev := ""
	lastLine := p.cur().Line
	for !p.eof() {
		t := p.cur()
		if depth == 0 {
			if t.Kind == TokKeyword && t.Text != "nil" && t.Text != "true" && t.Text != "false" {
				return
			}
			if t.Line > lastLine && !continuesType(prev) && !startsWithTypeCont(t) {
				return
			}
			if t.Text == ";" {
				p.pos++
				return
			}
		}
		switch t.Text {
		case "{", "(", "[", "<":
			depth++
		case "}", ")", "]":
			if depth > 0 {
				depth--
			}
		case ">":
			if depth > 0 {
				depth--
			}
		}
		prev = t.Text
		lastLine = t.Line
		p.pos++
	}
}

func continuesType(prev string) bool {
	switch prev {
	case "|", "&", ",", ":", "->", "?", ".", "<", "(", "{", "[", "=":
		return true
	}
	return false
}

func startsWithTypeCont(t Token) bool {
	switch t.Text {
	case "|", "&", "?":
		return true
	}
	return false
}

func (p *parser) skipType() {
	depth := 0
	prev := ""
	lastLine := p.cur().Line
	started := false
	for !p.eof() {
		t := p.cur()
		if depth == 0 {
			switch t.Text {
			case "=", ",", ";", ")", "]", "}", "+", "-", "*", "/", "//", "%", "^", "#", "==", "~=", "<=", ">=", "..", "..=", "::":
				return
			}
			if t.Kind == TokKeyword && t.Text != "nil" && t.Text != "true" && t.Text != "false" && t.Text != "function" {
				return
			}
			if started && t.Line > lastLine && !continuesType(prev) && !startsWithTypeCont(t) {
				return
			}
		}
		switch t.Text {
		case "{", "(", "[", "<":
			depth++
		case "}", ")", "]":
			if depth == 0 {
				return
			}
			depth--
		case ">":
			if depth > 0 {
				depth--
			}
		}
		prev = t.Text
		lastLine = t.Line
		started = true
		p.pos++
	}
}

func (p *parser) localStmt() (Stmt, error) {
	line := p.cur().Line
	p.pos++

	if p.at("function") {
		p.pos++
		name, err := p.expectName()
		if err != nil {
			return nil, err
		}
		fn, err := p.funcBody(line)
		if err != nil {
			return nil, err
		}
		return &FuncDeclStmt{Line: line, Target: &NameExpr{Line: line, Name: name}, IsLocal: true, Name: name, Func: fn}, nil
	}

	var names []string
	for {
		name, err := p.expectName()
		if err != nil {
			return nil, err
		}
		names = append(names, name)
		if p.at(":") {
			p.pos++
			p.skipType()
		}
		if p.at("<") {
			p.skipBracket("<", ">")
		}
		if !p.accept(",") {
			break
		}
	}

	var values []Expr
	if p.accept("=") {
		var err error
		values, err = p.exprList()
		if err != nil {
			return nil, err
		}
	}
	return &LocalStmt{Line: line, Names: names, Values: values}, nil
}

func (p *parser) funcDecl() (Stmt, error) {
	line := p.cur().Line
	p.pos++
	name, err := p.expectName()
	if err != nil {
		return nil, err
	}
	target := Expr(&NameExpr{Line: line, Name: name})
	for p.accept(".") {
		key, err := p.expectName()
		if err != nil {
			return nil, err
		}
		target = &IndexExpr{Line: line, Obj: target, Key: &StringExpr{Line: line, Value: key}, Dot: true}
	}
	method := ""
	if p.accept(":") {
		method, err = p.expectName()
		if err != nil {
			return nil, err
		}
	}
	fn, err := p.funcBody(line)
	if err != nil {
		return nil, err
	}
	if method != "" {
		fn.Params = append([]string{"self"}, fn.Params...)
	}
	return &FuncDeclStmt{Line: line, Target: target, Method: method, Func: fn}, nil
}

func (p *parser) funcBody(line int) (*FuncExpr, error) {
	if p.at("<") {
		p.skipBracket("<", ">")
	}
	if _, err := p.expect("("); err != nil {
		return nil, err
	}
	fn := &FuncExpr{Line: line}
	for !p.at(")") && !p.eof() {
		if p.at("...") {
			p.pos++
			fn.Vararg = true
			if p.at(":") {
				p.pos++
				p.skipType()
			}
		} else {
			name, err := p.expectName()
			if err != nil {
				return nil, err
			}
			fn.Params = append(fn.Params, name)
			if p.at(":") {
				p.pos++
				p.skipType()
			}
		}
		if !p.accept(",") {
			break
		}
	}
	if _, err := p.expect(")"); err != nil {
		return nil, err
	}
	if p.at(":") {
		p.pos++
		p.skipType()
	}
	body, err := p.parseBlock("end")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("end"); err != nil {
		return nil, err
	}
	fn.Body = body
	return fn, nil
}

func (p *parser) ifStmt() (Stmt, error) {
	line := p.cur().Line
	p.pos++
	stmt := &IfStmt{Line: line}
	for {
		cond, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("then"); err != nil {
			return nil, err
		}
		body, err := p.parseBlock("elseif", "else", "end")
		if err != nil {
			return nil, err
		}
		stmt.Branches = append(stmt.Branches, IfBranch{Cond: cond, Body: body})
		if p.accept("elseif") {
			continue
		}
		break
	}
	if p.accept("else") {
		body, err := p.parseBlock("end")
		if err != nil {
			return nil, err
		}
		stmt.Else = body
	}
	if _, err := p.expect("end"); err != nil {
		return nil, err
	}
	return stmt, nil
}

func (p *parser) whileStmt() (Stmt, error) {
	line := p.cur().Line
	p.pos++
	cond, err := p.expr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("do"); err != nil {
		return nil, err
	}
	body, err := p.parseBlock("end")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("end"); err != nil {
		return nil, err
	}
	return &WhileStmt{Line: line, Cond: cond, Body: body}, nil
}

func (p *parser) repeatStmt() (Stmt, error) {
	line := p.cur().Line
	p.pos++
	body, err := p.parseBlock("until")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("until"); err != nil {
		return nil, err
	}
	cond, err := p.expr()
	if err != nil {
		return nil, err
	}
	return &RepeatStmt{Line: line, Body: body, Cond: cond}, nil
}

func (p *parser) forStmt() (Stmt, error) {
	line := p.cur().Line
	p.pos++
	first, err := p.expectName()
	if err != nil {
		return nil, err
	}
	if p.at(":") {
		p.pos++
		p.skipType()
	}
	if p.accept("=") {
		start, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(","); err != nil {
			return nil, err
		}
		limit, err := p.expr()
		if err != nil {
			return nil, err
		}
		var step Expr
		if p.accept(",") {
			step, err = p.expr()
			if err != nil {
				return nil, err
			}
		}
		if _, err := p.expect("do"); err != nil {
			return nil, err
		}
		body, err := p.parseBlock("end")
		if err != nil {
			return nil, err
		}
		if _, err := p.expect("end"); err != nil {
			return nil, err
		}
		return &NumForStmt{Line: line, Var: first, Start: start, Limit: limit, Step: step, Body: body}, nil
	}

	names := []string{first}
	for p.accept(",") {
		name, err := p.expectName()
		if err != nil {
			return nil, err
		}
		names = append(names, name)
		if p.at(":") {
			p.pos++
			p.skipType()
		}
	}
	if _, err := p.expect("in"); err != nil {
		return nil, err
	}
	exprs, err := p.exprList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("do"); err != nil {
		return nil, err
	}
	body, err := p.parseBlock("end")
	if err != nil {
		return nil, err
	}
	if _, err := p.expect("end"); err != nil {
		return nil, err
	}
	return &GenForStmt{Line: line, Names: names, Exprs: exprs, Body: body}, nil
}

func (p *parser) returnStmt() (Stmt, error) {
	line := p.cur().Line
	p.pos++
	stmt := &ReturnStmt{Line: line}
	switch p.cur().Text {
	case "end", "else", "elseif", "until", ";":
		p.accept(";")
		return stmt, nil
	}
	if p.eof() {
		return stmt, nil
	}
	values, err := p.exprList()
	if err != nil {
		return nil, err
	}
	stmt.Values = values
	p.accept(";")
	return stmt, nil
}

func isCompoundOp(op string) bool {
	switch op {
	case "+=", "-=", "*=", "/=", "//=", "%=", "^=", "..=", "&=", "|=", "<<=", ">>=":
		return true
	}
	return false
}

func (p *parser) exprStmt() (Stmt, error) {
	line := p.cur().Line
	first, err := p.suffixedExpr()
	if err != nil {
		return nil, err
	}

	if call, ok := first.(*CallExpr); ok && !p.at(",") && !p.at("=") && !isCompoundOp(p.cur().Text) {
		return &CallStmt{Line: line, Call: call}, nil
	}

	targets := []Expr{first}
	for p.accept(",") {
		e, err := p.suffixedExpr()
		if err != nil {
			return nil, err
		}
		targets = append(targets, e)
	}

	if isCompoundOp(p.cur().Text) {
		if len(targets) != 1 {
			return nil, p.errorf("compound assignment takes a single target")
		}
		op := p.cur().Text
		p.pos++
		value, err := p.expr()
		if err != nil {
			return nil, err
		}
		return &CompoundStmt{Line: line, Target: targets[0], Op: op[:len(op)-1], Value: value}, nil
	}

	if _, err := p.expect("="); err != nil {
		return nil, err
	}
	for _, tgt := range targets {
		switch tgt.(type) {
		case *NameExpr, *IndexExpr:
		default:
			return nil, p.errorf("cannot assign to this expression")
		}
	}
	values, err := p.exprList()
	if err != nil {
		return nil, err
	}
	return &AssignStmt{Line: line, Targets: targets, Values: values}, nil
}

func (p *parser) exprList() ([]Expr, error) {
	var list []Expr
	for {
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		list = append(list, e)
		if !p.accept(",") {
			break
		}
	}
	return list, nil
}

func (p *parser) expr() (Expr, error) { return p.binExpr(0) }

var unaryOps = map[string]bool{"-": true, "#": true, "~": true}

func (p *parser) binExpr(limit int) (Expr, error) {
	var left Expr
	if unaryOps[p.cur().Text] && p.cur().Kind == TokOp || p.at("not") {
		line := p.cur().Line
		op := p.cur().Text
		p.pos++
		e, err := p.binExpr(11)
		if err != nil {
			return nil, err
		}
		left = &UnExpr{Line: line, Op: op, E: e}
	} else {
		e, err := p.simpleExpr()
		if err != nil {
			return nil, err
		}
		left = e
	}

	for {
		if p.at("::") {
			p.pos++
			p.skipType()
			continue
		}
		info, ok := binPrec[p.cur().Text]
		if !ok || info.prec <= limit {
			break
		}
		op := p.cur()
		p.pos++
		var right Expr
		var err error
		if info.right {
			right, err = p.binExpr(info.prec - 1)
		} else {
			right, err = p.binExpr(info.prec)
		}
		if err != nil {
			return nil, err
		}
		left = &BinExpr{Line: op.Line, Op: op.Text, L: left, R: right}
	}
	return left, nil
}

func (p *parser) simpleExpr() (Expr, error) {
	t := p.cur()
	switch t.Kind {
	case TokNumber:
		p.pos++
		return &NumberExpr{Line: t.Line, Raw: t.Text}, nil
	case TokString:
		p.pos++
		return &StringExpr{Line: t.Line, Value: t.Str}, nil
	}
	if t.Kind == TokKeyword {
		switch t.Text {
		case "nil":
			p.pos++
			return &NilExpr{Line: t.Line}, nil
		case "true":
			p.pos++
			return &BoolExpr{Line: t.Line, Value: true}, nil
		case "false":
			p.pos++
			return &BoolExpr{Line: t.Line, Value: false}, nil
		case "function":
			p.pos++
			return p.funcBody(t.Line)
		}
	}
	if t.Kind == TokOp {
		switch t.Text {
		case "...":
			p.pos++
			return &VarargExpr{Line: t.Line}, nil
		case "{":
			return p.tableExpr()
		case "(":
			p.pos++
			inner, err := p.expr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(")"); err != nil {
				return nil, err
			}
			return p.suffixes(&ParenExpr{Line: t.Line, E: inner})
		}
	}
	if t.Kind == TokName {
		return p.suffixedExpr()
	}
	return nil, p.errorf("unexpected %s", t.desc())
}

func (p *parser) tableExpr() (Expr, error) {
	line := p.cur().Line
	p.pos++
	table := &TableExpr{Line: line}
	for !p.at("}") && !p.eof() {
		switch {
		case p.accept("["):
			key, err := p.expr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect("]"); err != nil {
				return nil, err
			}
			if _, err := p.expect("="); err != nil {
				return nil, err
			}
			value, err := p.expr()
			if err != nil {
				return nil, err
			}
			table.Fields = append(table.Fields, TableField{Kind: FieldIndexed, Key: key, Value: value})
		case p.cur().Kind == TokName && p.peek(1).Text == "=":
			name := p.cur().Text
			p.pos += 2
			value, err := p.expr()
			if err != nil {
				return nil, err
			}
			table.Fields = append(table.Fields, TableField{Kind: FieldNamed, Name: name, Value: value})
		default:
			value, err := p.expr()
			if err != nil {
				return nil, err
			}
			table.Fields = append(table.Fields, TableField{Kind: FieldPositional, Value: value})
		}
		if !p.accept(",") && !p.accept(";") {
			break
		}
	}
	if _, err := p.expect("}"); err != nil {
		return nil, err
	}
	return table, nil
}

func (p *parser) suffixedExpr() (Expr, error) {
	var e Expr
	t := p.cur()
	if t.Kind == TokName {
		p.pos++
		e = &NameExpr{Line: t.Line, Name: t.Text}
	} else if p.at("(") {
		p.pos++
		inner, err := p.expr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(")"); err != nil {
			return nil, err
		}
		e = &ParenExpr{Line: t.Line, E: inner}
	} else {
		return nil, p.errorf("unexpected %s", t.desc())
	}

	return p.suffixes(e)
}

// suffixes parses the trailing `.name`, `[expr]`, `:name(args)`, `(args)`,
// `{...}`, `"str"`, and `:: Type` forms that may follow any prefix expression.
func (p *parser) suffixes(e Expr) (Expr, error) {
	t := p.cur()
	for {
		switch {
		case p.accept("."):
			key, err := p.expectName()
			if err != nil {
				return nil, err
			}
			e = &IndexExpr{Line: t.Line, Obj: e, Key: &StringExpr{Line: t.Line, Value: key}, Dot: true}
		case p.accept("["):
			key, err := p.expr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect("]"); err != nil {
				return nil, err
			}
			e = &IndexExpr{Line: t.Line, Obj: e, Key: key}
		case p.accept(":"):
			name, err := p.expectName()
			if err != nil {
				return nil, err
			}
			args, err := p.callArgs()
			if err != nil {
				return nil, err
			}
			e = &CallExpr{Line: t.Line, Fn: e, Method: name, Args: args}
		case p.at("(") || p.at("{") || p.cur().Kind == TokString:
			args, err := p.callArgs()
			if err != nil {
				return nil, err
			}
			e = &CallExpr{Line: t.Line, Fn: e, Args: args}
		case p.accept("::"):
			p.skipType()
		default:
			return e, nil
		}
	}
}

func (p *parser) callArgs() ([]Expr, error) {
	if p.cur().Kind == TokString {
		s := p.cur()
		p.pos++
		return []Expr{&StringExpr{Line: s.Line, Value: s.Str}}, nil
	}
	if p.at("{") {
		table, err := p.tableExpr()
		if err != nil {
			return nil, err
		}
		return []Expr{table}, nil
	}
	if _, err := p.expect("("); err != nil {
		return nil, err
	}
	if p.at(")") {
		p.pos++
		return nil, nil
	}
	args, err := p.exprList()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(")"); err != nil {
		return nil, err
	}
	return args, nil
}
