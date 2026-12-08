package engine

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type lexer struct {
	src  string
	pos  int
	line int
	toks []Token
}

func Lex(src string) ([]Token, error) {
	l := &lexer{src: src, line: 1}
	if err := l.run(); err != nil {
		return nil, err
	}
	l.push(TokEOF, "", "")
	return l.toks, nil
}

func (l *lexer) push(kind TokKind, text, str string) {
	l.toks = append(l.toks, Token{Kind: kind, Text: text, Str: str, Line: l.line})
}

func (l *lexer) peek(n int) byte {
	if l.pos+n >= len(l.src) {
		return 0
	}
	return l.src[l.pos+n]
}

func (l *lexer) run() error {
	if strings.HasPrefix(l.src, "\xef\xbb\xbf") {
		l.pos += 3
	}
	if strings.HasPrefix(l.src[l.pos:], "#!") {
		l.skipLine()
	}

	for l.pos < len(l.src) {
		c := l.src[l.pos]
		switch c {
		case ' ', '\t', '\r', '\v', '\f':
			l.pos++
		case '\n':
			l.line++
			l.pos++
		case '-':
			if l.peek(1) == '-' {
				if err := l.comment(); err != nil {
					return err
				}
				continue
			}
			if err := l.operator(); err != nil {
				return err
			}
		case '@':
			l.pos++
			l.scanName()
		case '\'', '"':
			if err := l.shortString(c); err != nil {
				return err
			}
		case '[':
			if lvl, ok := l.longLevel(l.pos); ok {
				if err := l.longString(lvl); err != nil {
					return err
				}
			} else if err := l.operator(); err != nil {
				return err
			}
		case '`':
			return l.errorf("backtick string interpolation is not supported yet")
		default:
			switch {
			case isDigit(c) || (c == '.' && isDigit(l.peek(1))):
				if err := l.number(); err != nil {
					return err
				}
			case isNameStart(c):
				l.scanName()
			default:
				if c >= 0x80 {
					return l.errorf("non-ASCII character in code")
				}
				if err := l.operator(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (l *lexer) errorf(format string, args ...any) error {
	return fmt.Errorf("line %d: %s", l.line, fmt.Sprintf(format, args...))
}

func (l *lexer) skipLine() {
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		l.pos++
	}
}

func (l *lexer) scanName() {
	start := l.pos
	for l.pos < len(l.src) && isNamePart(l.src[l.pos]) {
		l.pos++
	}
	name := l.src[start:l.pos]
	if keywords[name] {
		l.push(TokKeyword, name, "")
		return
	}
	l.push(TokName, name, "")
}

func (l *lexer) number() error {
	start := l.pos
	if l.src[l.pos] == '0' && l.pos+1 < len(l.src) && (l.src[l.pos+1] == 'x' || l.src[l.pos+1] == 'X') {
		l.pos += 2
		for l.pos < len(l.src) && (isHexDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
			l.pos++
		}
		if l.pos < len(l.src) && l.src[l.pos] == '.' {
			l.pos++
			for l.pos < len(l.src) && (isHexDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
				l.pos++
			}
		}
		if l.pos < len(l.src) && (l.src[l.pos] == 'p' || l.src[l.pos] == 'P') {
			l.pos++
			if l.pos < len(l.src) && (l.src[l.pos] == '+' || l.src[l.pos] == '-') {
				l.pos++
			}
			for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
				l.pos++
			}
		}
	} else if l.src[l.pos] == '0' && l.pos+1 < len(l.src) && (l.src[l.pos+1] == 'b' || l.src[l.pos+1] == 'B') {
		l.pos += 2
		for l.pos < len(l.src) && (l.src[l.pos] == '0' || l.src[l.pos] == '1' || l.src[l.pos] == '_') {
			l.pos++
		}
	} else {
		if l.src[l.pos] == '.' {
			l.pos++
			for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
				l.pos++
			}
		} else {
			for l.pos < len(l.src) && (isDigit(l.src[l.pos]) || l.src[l.pos] == '_') {
				l.pos++
			}
			if l.pos < len(l.src) && l.src[l.pos] == '.' && l.peek(1) != '.' {
				l.pos++
				for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
					l.pos++
				}
			}
		}
		if l.pos < len(l.src) && (l.src[l.pos] == 'e' || l.src[l.pos] == 'E') {
			l.pos++
			if l.pos < len(l.src) && (l.src[l.pos] == '+' || l.src[l.pos] == '-') {
				l.pos++
			}
			for l.pos < len(l.src) && isDigit(l.src[l.pos]) {
				l.pos++
			}
		}
	}
	raw := l.src[start:l.pos]
	if l.pos < len(l.src) && isNamePart(l.src[l.pos]) {
		return l.errorf("malformed number near %q", l.src[start:])
	}
	if l.pos < len(l.src) && l.src[l.pos] == '.' && l.peek(1) == '.' {
		// 1..2 lexes as number, concat, number
	} else if l.pos < len(l.src) && l.src[l.pos] == ':' && l.peek(1) == ':' {
		// allow `1::number` type cast
	}
	l.push(TokNumber, raw, "")
	return nil
}

func (l *lexer) operator() error {
	for _, op := range operators {
		if strings.HasPrefix(l.src[l.pos:], op) {
			l.pos += len(op)
			l.push(TokOp, op, "")
			return nil
		}
	}
	return l.errorf("unexpected character %q", l.src[l.pos])
}

func (l *lexer) comment() error {
	l.pos += 2
	if l.pos < len(l.src) && l.src[l.pos] == '[' {
		if lvl, ok := l.longLevel(l.pos); ok {
			l.pos += lvl + 2
			_, err := l.consumeLong(lvl)
			return err
		}
	}
	l.skipLine()
	return nil
}

func (l *lexer) longLevel(at int) (int, bool) {
	i := at + 1
	level := 0
	for i < len(l.src) && l.src[i] == '=' {
		level++
		i++
	}
	if i < len(l.src) && l.src[i] == '[' {
		return level, true
	}
	return 0, false
}

func (l *lexer) longString(level int) error {
	rawStart := l.pos
	l.pos += level + 2
	body, err := l.consumeLong(level)
	if err != nil {
		return err
	}
	raw := l.src[rawStart:l.pos]
	if strings.HasPrefix(body, "\n") {
		body = body[1:]
	}
	l.push(TokString, raw, body)
	return nil
}

func (l *lexer) consumeLong(level int) (string, error) {
	start := l.pos
	closer := "]" + strings.Repeat("=", level) + "]"
	for l.pos < len(l.src) {
		if strings.HasPrefix(l.src[l.pos:], closer) {
			body := l.src[start:l.pos]
			l.pos += len(closer)
			return body, nil
		}
		if l.src[l.pos] == '\n' {
			l.line++
		}
		l.pos++
	}
	return "", l.errorf("unfinished long string or comment")
}

func (l *lexer) shortString(quote byte) error {
	line := l.line
	l.pos++
	var b strings.Builder
	for {
		if l.pos >= len(l.src) {
			return fmt.Errorf("line %d: unfinished string", line)
		}
		c := l.src[l.pos]
		if c == quote {
			l.pos++
			break
		}
		if c == '\n' {
			return fmt.Errorf("line %d: unfinished string", line)
		}
		if c != '\\' {
			b.WriteByte(c)
			l.pos++
			continue
		}
		l.pos++
		if l.pos >= len(l.src) {
			return fmt.Errorf("line %d: unfinished string", line)
		}
		e := l.src[l.pos]
		switch e {
		case 'a':
			b.WriteByte(7)
			l.pos++
		case 'b':
			b.WriteByte(8)
			l.pos++
		case 'f':
			b.WriteByte(12)
			l.pos++
		case 'n':
			b.WriteByte(10)
			l.pos++
		case 'r':
			b.WriteByte(13)
			l.pos++
		case 't':
			b.WriteByte(9)
			l.pos++
		case 'v':
			b.WriteByte(11)
			l.pos++
		case '\\', '"', '\'', '`':
			b.WriteByte(e)
			l.pos++
		case '\n':
			b.WriteByte('\n')
			l.line++
			l.pos++
		case '\r':
			b.WriteByte('\n')
			if l.peek(1) == '\n' {
				l.pos++
			}
			l.line++
			l.pos++
		case 'x':
			l.pos++
			if l.pos+1 >= len(l.src) || !isHexDigit(l.src[l.pos]) || !isHexDigit(l.src[l.pos+1]) {
				return fmt.Errorf("line %d: hex escape without digits", l.line)
			}
			b.WriteByte(byte(hexVal(l.src[l.pos])<<4 | hexVal(l.src[l.pos+1])))
			l.pos += 2
		case 'z':
			l.pos++
			for l.pos < len(l.src) {
				w := l.src[l.pos]
				if w == '\n' {
					l.line++
				} else if w != ' ' && w != '\t' && w != '\r' && w != '\v' && w != '\f' {
					break
				}
				l.pos++
			}
		case 'u':
			l.pos++
			if l.pos >= len(l.src) || l.src[l.pos] != '{' {
				return fmt.Errorf("line %d: malformed unicode escape", l.line)
			}
			l.pos++
			var cp rune
			digits := 0
			for l.pos < len(l.src) && l.src[l.pos] != '}' {
				if !isHexDigit(l.src[l.pos]) {
					return fmt.Errorf("line %d: malformed unicode escape", l.line)
				}
				cp = cp<<4 | rune(hexVal(l.src[l.pos]))
				digits++
				l.pos++
			}
			if digits == 0 || l.pos >= len(l.src) {
				return fmt.Errorf("line %d: malformed unicode escape", l.line)
			}
			l.pos++
			var buf [utf8.UTFMax]byte
			n := utf8.EncodeRune(buf[:], cp)
			b.Write(buf[:n])
		default:
			if !isDigit(e) {
				return fmt.Errorf("line %d: invalid escape sequence '\\%c'", l.line, e)
			}
			var v int
			digits := 0
			for digits < 3 && l.pos < len(l.src) && isDigit(l.src[l.pos]) {
				v = v*10 + int(l.src[l.pos]-'0')
				l.pos++
				digits++
			}
			if v > 255 {
				return fmt.Errorf("line %d: decimal escape too large", l.line)
			}
			b.WriteByte(byte(v))
		}
	}
	l.push(TokString, "", b.String())
	return nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isHexDigit(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return 0
}

func isNameStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isNamePart(c byte) bool {
	return isNameStart(c) || isDigit(c)
}
