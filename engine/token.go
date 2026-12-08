package engine

import "fmt"

type TokKind uint8

const (
	TokEOF TokKind = iota
	TokName
	TokNumber
	TokString
	TokKeyword
	TokOp
)

type Token struct {
	Kind TokKind
	Text string
	Str  string
	Line int
}

func (t Token) Is(text string) bool { return t.Text == text }

func (t Token) desc() string {
	switch t.Kind {
	case TokEOF:
		return "end of file"
	case TokString:
		return "string literal"
	default:
		return fmt.Sprintf("'%s'", t.Text)
	}
}

var keywords = map[string]bool{
	"and": true, "break": true, "do": true, "else": true, "elseif": true,
	"end": true, "false": true, "for": true, "function": true, "goto": true,
	"if": true, "in": true, "local": true, "nil": true, "not": true, "or": true,
	"repeat": true, "return": true, "then": true, "true": true, "until": true,
	"while": true,
}

// operators are matched longest-first.
var operators = []string{
	"...", "..=", "//=", "<<=", ">>=",
	"..", "::", "->", "==", "~=", "<=", ">=", "<<", ">>", "//",
	"+=", "-=", "*=", "/=", "%=", "^=", "&=", "|=",
	"+", "-", "*", "/", "%", "^", "#", "&", "~", "|", "<", ">", "=",
	"(", ")", "{", "}", "[", "]", ";", ":", ",", ".", "?",
}
