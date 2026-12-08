package engine

// Block is a list of statements forming a scope.
type Block struct {
	Stmts []Stmt
}

type Node interface{ nodeLine() int }

type Expr interface {
	Node
	exprNode()
}

type Stmt interface {
	Node
	stmtNode()
}

type NilExpr struct{ Line int }

type BoolExpr struct {
	Line  int
	Value bool
}

type NumberExpr struct {
	Line int
	Raw  string
}

type StringExpr struct {
	Line  int
	Value string
}

type VarargExpr struct{ Line int }

type NameExpr struct {
	Line int
	Name string
}

type IndexExpr struct {
	Line int
	Obj  Expr
	Key  Expr
	Dot  bool
}

type CallExpr struct {
	Line   int
	Fn     Expr
	Args   []Expr
	Method string
}

type FuncExpr struct {
	Line   int
	Params []string
	Vararg bool
	Body   *Block
}

type TableFieldKind uint8

const (
	FieldPositional TableFieldKind = iota
	FieldNamed
	FieldIndexed
)

type TableField struct {
	Kind  TableFieldKind
	Name  string
	Key   Expr
	Value Expr
}

type TableExpr struct {
	Line   int
	Fields []TableField
}

type BinExpr struct {
	Line int
	Op   string
	L    Expr
	R    Expr
}

type UnExpr struct {
	Line int
	Op   string
	E    Expr
}

type ParenExpr struct {
	Line int
	E    Expr
}

func (*NilExpr) nodeLine() int    { return 0 }
func (e *NilExpr) exprNode()      {}
func (e *BoolExpr) nodeLine() int { return e.Line }
func (e *BoolExpr) exprNode()     {}
func (e *NumberExpr) nodeLine() int {
	return e.Line
}
func (e *NumberExpr) exprNode()     {}
func (e *StringExpr) nodeLine() int { return e.Line }
func (e *StringExpr) exprNode()     {}
func (e *VarargExpr) nodeLine() int { return e.Line }
func (e *VarargExpr) exprNode()     {}
func (e *NameExpr) nodeLine() int   { return e.Line }
func (e *NameExpr) exprNode()       {}
func (e *IndexExpr) nodeLine() int  { return e.Line }
func (e *IndexExpr) exprNode()      {}
func (e *CallExpr) nodeLine() int   { return e.Line }
func (e *CallExpr) exprNode()       {}
func (e *FuncExpr) nodeLine() int   { return e.Line }
func (e *FuncExpr) exprNode()       {}
func (e *TableExpr) nodeLine() int  { return e.Line }
func (e *TableExpr) exprNode()      {}
func (e *BinExpr) nodeLine() int    { return e.Line }
func (e *BinExpr) exprNode()        {}
func (e *UnExpr) nodeLine() int     { return e.Line }
func (e *UnExpr) exprNode()         {}
func (e *ParenExpr) nodeLine() int  { return e.Line }
func (e *ParenExpr) exprNode()      {}

type LocalStmt struct {
	Line   int
	Names  []string
	Values []Expr
}

type AssignStmt struct {
	Line    int
	Targets []Expr
	Values  []Expr
}

type CompoundStmt struct {
	Line   int
	Target Expr
	Op     string
	Value  Expr
}

type CallStmt struct {
	Line int
	Call *CallExpr
}

type DoStmt struct {
	Line int
	Body *Block
}

type WhileStmt struct {
	Line int
	Cond Expr
	Body *Block
}

type RepeatStmt struct {
	Line int
	Body *Block
	Cond Expr
}

type IfBranch struct {
	Cond Expr
	Body *Block
}

type IfStmt struct {
	Line     int
	Branches []IfBranch
	Else     *Block
}

type NumForStmt struct {
	Line  int
	Var   string
	Start Expr
	Limit Expr
	Step  Expr
	Body  *Block
}

type GenForStmt struct {
	Line  int
	Names []string
	Exprs []Expr
	Body  *Block
}

type FuncDeclStmt struct {
	Line    int
	Target  Expr
	Method  string
	IsLocal bool
	Name    string
	Func    *FuncExpr
}

type ReturnStmt struct {
	Line   int
	Values []Expr
}

type BreakStmt struct{ Line int }

type ContinueStmt struct{ Line int }

func (s *LocalStmt) nodeLine() int    { return s.Line }
func (s *LocalStmt) stmtNode()        {}
func (s *AssignStmt) nodeLine() int   { return s.Line }
func (s *AssignStmt) stmtNode()       {}
func (s *CompoundStmt) nodeLine() int { return s.Line }
func (s *CompoundStmt) stmtNode()     {}
func (s *CallStmt) nodeLine() int     { return s.Line }
func (s *CallStmt) stmtNode()         {}
func (s *DoStmt) nodeLine() int       { return s.Line }
func (s *DoStmt) stmtNode()           {}
func (s *WhileStmt) nodeLine() int    { return s.Line }
func (s *WhileStmt) stmtNode()        {}
func (s *RepeatStmt) nodeLine() int   { return s.Line }
func (s *RepeatStmt) stmtNode()       {}
func (s *IfStmt) nodeLine() int       { return s.Line }
func (s *IfStmt) stmtNode()           {}
func (s *NumForStmt) nodeLine() int   { return s.Line }
func (s *NumForStmt) stmtNode()       {}
func (s *GenForStmt) nodeLine() int   { return s.Line }
func (s *GenForStmt) stmtNode()       {}
func (s *FuncDeclStmt) nodeLine() int { return s.Line }
func (s *FuncDeclStmt) stmtNode()     {}
func (s *ReturnStmt) nodeLine() int   { return s.Line }
func (s *ReturnStmt) stmtNode()       {}
func (s *BreakStmt) nodeLine() int    { return s.Line }
func (s *BreakStmt) stmtNode()        {}
func (s *ContinueStmt) nodeLine() int { return s.Line }
func (s *ContinueStmt) stmtNode()     {}

// RawStmt emits prebuilt Lua source verbatim. Passes use it for injected
// bootstrap code that does not need AST-level rewriting.
type RawStmt struct {
	Line int
	Code string
}

func (s *RawStmt) nodeLine() int { return s.Line }
func (s *RawStmt) stmtNode()     {}
