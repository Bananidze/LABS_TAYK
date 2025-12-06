package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// ---------------- Lexer ----------------

type TokenType string

const (
	T_EOF   TokenType = "EOF"
	T_NUM   TokenType = "NUMBER"
	T_ID    TokenType = "ID"
	T_STR   TokenType = "STR"
	T_PLUS  TokenType = "+"
	T_MINUS TokenType = "-"
	T_MUL   TokenType = "*"
	T_DIV   TokenType = "/"
	T_EQ    TokenType = "=="
	T_ASSIGN TokenType = "="
	T_NEQ   TokenType = "!="
	T_LT    TokenType = "<"
	T_GT    TokenType = ">"
	T_LE    TokenType = "<="
	T_GE    TokenType = ">="
	T_LP    TokenType = "("
	T_RP    TokenType = ")"
	T_LBR   TokenType = "{"
	T_RBR   TokenType = "}"
	T_COMMA TokenType = ","
	T_SEMI  TokenType = ";"

	// Keywords:
	K_PRINT TokenType = "PRINT"
	K_SCAN  TokenType = "SCAN"
	K_FOR   TokenType = "FOR"
	K_TO    TokenType = "TO"
	K_IF    TokenType = "IF"
	K_ELSE  TokenType = "ELSE"
)

var keywords = map[string]TokenType{
	"print": K_PRINT,
	"scan":  K_SCAN,
	"for":   K_FOR,
	"to":    K_TO,
	"if":    K_IF,
	"else":  K_ELSE,
}

type Token struct {
	Typ   TokenType
	Value string
	Pos   int // byte position
}

type Lexer struct {
	src  string
	i    int
	runeReader []rune
	pos  int
}

func NewLexer(s string) *Lexer {
	r := []rune(s)
	return &Lexer{src: s, runeReader: r, i: 0, pos:0}
}

func (l *Lexer) peek() rune {
	if l.i >= len(l.runeReader) {
		return 0
	}
	return l.runeReader[l.i]
}

func (l *Lexer) next() rune {
	if l.i >= len(l.runeReader) {
		l.pos++
		return 0
	}
	r := l.runeReader[l.i]
	l.i++
	l.pos++
	return r
}

func (l *Lexer) skipWhitespace() {
	for {
		r := l.peek()
		if r == 0 {
			return
		}
		if unicode.IsSpace(r) {
			l.next()
			continue
		}
		// comments not specified; ignore
		return
	}
}

func (l *Lexer) readNumber(startPos int) Token {
	var sb strings.Builder
	for {
		r := l.peek()
		if r == 0 || !unicode.IsDigit(r) {
			break
		}
		sb.WriteRune(l.next())
	}
	return Token{Typ: T_NUM, Value: sb.String(), Pos: startPos}
}

func (l *Lexer) readIdentOrKeyword(startPos int) Token {
	var sb strings.Builder
	for {
		r := l.peek()
		if r == 0 || !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			break
		}
		sb.WriteRune(l.next())
	}
	s := sb.String()
	if kw, ok := keywords[s]; ok {
		return Token{Typ: kw, Value: s, Pos: startPos}
	}
	return Token{Typ: T_ID, Value: s, Pos: startPos}
}

func (l *Lexer) readString(startPos int) (Token, error) {
	// assume opening quote already consumed
	var sb strings.Builder
	for {
		r := l.next()
		if r == 0 {
			return Token{}, fmt.Errorf("unterminated string at pos %d", startPos)
		}
		if r == '"' {
			break
		}
		if r == '\\' {
			// escape
			n := l.next()
			if n == 0 {
				return Token{}, fmt.Errorf("unterminated escape in string at pos %d", startPos)
			}
			switch n {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case '\\':
				sb.WriteRune('\\')
			case '"':
				sb.WriteRune('"')
			default:
				// unknown escape -> keep literal
				sb.WriteRune(n)
			}
			continue
		}
		sb.WriteRune(r)
	}
	return Token{Typ: T_STR, Value: sb.String(), Pos: startPos}, nil
}

func (l *Lexer) NextToken() (Token, error) {
	l.skipWhitespace()
	startPos := l.pos
	r := l.peek()
	if r == 0 {
		return Token{Typ: T_EOF, Value: "", Pos: l.pos}, nil
	}
	// numbers
	if unicode.IsDigit(r) {
		return l.readNumber(startPos), nil
	}
	// identifiers / keywords
	if unicode.IsLetter(r) || r == '_' {
		return l.readIdentOrKeyword(startPos), nil
	}
	// strings
	if r == '"' {
		l.next() // consume "
		return l.readString(startPos)
	}
	// two-char operators first
	if r == '=' {
		l.next()
		if l.peek() == '=' {
			l.next()
			return Token{Typ: T_EQ, Value: "==", Pos: startPos}, nil
		}
		return Token{Typ: T_ASSIGN, Value: "=", Pos: startPos}, nil
	}
	if r == '!' {
		l.next()
		if l.peek() == '=' {
			l.next()
			return Token{Typ: T_NEQ, Value: "!=", Pos: startPos}, nil
		}
		return Token{}, fmt.Errorf("unexpected '!' at pos %d", startPos)
	}
	if r == '<' {
		l.next()
		if l.peek() == '=' {
			l.next()
			return Token{Typ: T_LE, Value: "<=", Pos: startPos}, nil
		}
		return Token{Typ: T_LT, Value: "<", Pos: startPos}, nil
	}
	if r == '>' {
		l.next()
		if l.peek() == '=' {
			l.next()
			return Token{Typ: T_GE, Value: ">=", Pos: startPos}, nil
		}
		return Token{Typ: T_GT, Value: ">", Pos: startPos}, nil
	}
	// single-char tokens
	switch r {
	case '+':
		l.next(); return Token{Typ: T_PLUS, Value: "+", Pos: startPos}, nil
	case '-':
		l.next(); return Token{Typ: T_MINUS, Value: "-", Pos: startPos}, nil
	case '*':
		l.next(); return Token{Typ: T_MUL, Value: "*", Pos: startPos}, nil
	case '/':
		l.next(); return Token{Typ: T_DIV, Value: "/", Pos: startPos}, nil
	case '(':
		l.next(); return Token{Typ: T_LP, Value: "(", Pos: startPos}, nil
	case ')':
		l.next(); return Token{Typ: T_RP, Value: ")", Pos: startPos}, nil
	case '{':
		l.next(); return Token{Typ: T_LBR, Value: "{", Pos: startPos}, nil
	case '}':
		l.next(); return Token{Typ: T_RBR, Value: "}", Pos: startPos}, nil
	case ',':
		l.next(); return Token{Typ: T_COMMA, Value: ",", Pos: startPos}, nil
	case ';':
		l.next(); return Token{Typ: T_SEMI, Value: ";", Pos: startPos}, nil
	}
	return Token{}, fmt.Errorf("unexpected character '%c' at pos %d", r, startPos)
}

// ---------------- Parser / AST ----------------

type Node interface{}

type Expr interface {
	Node
}

type Stmt interface {
	Node
}

type NumLit struct {
	Val int
}

type VarRef struct {
	Name string
}

type BinOp struct {
	Op    TokenType
	Left  Expr
	Right Expr
}

type StrLit struct {
	Val string
}

// statements
type PrintStmt struct {
	Items []interface{} // either *StrLit or Expr
}

type ScanStmt struct {
	Name string
}

type AssignStmt struct {
	Name string
	Expr Expr
}

type ForStmt struct {
	VarName string
	Start   Expr
	End     Expr
	Body    []Stmt
}

type IfStmt struct {
	Cond Expr // comparison node encoded as BinOp with cmp op
	Then []Stmt
	Else []Stmt
}

type Parser struct {
	lexer *Lexer
	cur   Token
	peeked bool
	err   error
}

func NewParser(src string) (*Parser, error) {
	l := NewLexer(src)
	p := &Parser{lexer: l}
	tok, err := p.lexer.NextToken()
	if err != nil {
		return nil, err
	}
	p.cur = tok
	p.peeked = true
	return p, nil
}

func (p *Parser) next() error {
	tok, err := p.lexer.NextToken()
	if err != nil {
		return err
	}
	p.cur = tok
	return nil
}

func (p *Parser) expect(tt TokenType) error {
	if p.cur.Typ != tt {
		return fmt.Errorf("expected %s but got %s at pos %d", tt, p.cur.Typ, p.cur.Pos)
	}
	return p.next()
}

func (p *Parser) parseProgram() ([]Stmt, error) {
	var stmts []Stmt
	for p.cur.Typ != T_EOF {
		// Skip possible stray RBR (shouldn't happen) or handle gracefully
		if p.cur.Typ == T_RBR {
			// end of block; leave it to caller
			break
		}
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		if s != nil {
			stmts = append(stmts, s)
		}
	}
	return stmts, nil
}

func (p *Parser) parseStmt() (Stmt, error) {
	switch p.cur.Typ {
	case K_PRINT:
		return p.parsePrint()
	case K_SCAN:
		return p.parseScan()
	case K_FOR:
		return p.parseFor()
	case K_IF:
		return p.parseIf()
	case T_ID:
		return p.parseAssign()
	case T_SEMI:
		// skip empty statement
		_ = p.next()
		return nil, nil
	default:
		return nil, fmt.Errorf("unexpected token %s at pos %d", p.cur.Typ, p.cur.Pos)
	}
}

func (p *Parser) parsePrint() (Stmt, error) {
	// print item (, item)* ;
	if err := p.expect(K_PRINT); err != nil {
		return nil, err
	}
	items := []interface{}{}
	for {
		if p.cur.Typ == T_STR {
			items = append(items, &StrLit{Val: p.cur.Value})
			if err := p.next(); err != nil {
				return nil, err
			}
		} else {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			items = append(items, expr)
		}
		if p.cur.Typ == T_COMMA {
			if err := p.next(); err != nil {
				return nil, err
			}
			continue
		}
		break
	}
	if p.cur.Typ != T_SEMI {
		return nil, fmt.Errorf("expected ';' after print at pos %d", p.cur.Pos)
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	return &PrintStmt{Items: items}, nil
}

func (p *Parser) parseScan() (Stmt, error) {
	if err := p.expect(K_SCAN); err != nil {
		return nil, err
	}
	if p.cur.Typ != T_ID {
		return nil, fmt.Errorf("expected identifier after scan at pos %d", p.cur.Pos)
	}
	name := p.cur.Value
	if err := p.next(); err != nil {
		return nil, err
	}
	if p.cur.Typ != T_SEMI {
		return nil, fmt.Errorf("expected ';' after scan at pos %d", p.cur.Pos)
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	return &ScanStmt{Name: name}, nil
}

func (p *Parser) parseAssign() (Stmt, error) {
	// ID = expr ;
	name := p.cur.Value
	if err := p.next(); err != nil {
		return nil, err
	}
	if p.cur.Typ != T_ASSIGN {
		return nil, fmt.Errorf("expected '=' after identifier at pos %d", p.cur.Pos)
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.cur.Typ == T_SEMI {
		if err := p.next(); err != nil {
			return nil, err
		}
	}
	return &AssignStmt{Name: name, Expr: expr}, nil
}

func (p *Parser) parseFor() (Stmt, error) {
	if err := p.expect(K_FOR); err != nil {
		return nil, err
	}
	if p.cur.Typ != T_ID {
		return nil, fmt.Errorf("expected identifier after for at pos %d", p.cur.Pos)
	}
	varName := p.cur.Value
	if err := p.next(); err != nil {
		return nil, err
	}
	if p.cur.Typ != T_ASSIGN {
		return nil, fmt.Errorf("expected '=' in for at pos %d", p.cur.Pos)
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	startExpr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.cur.Typ != K_TO {
		return nil, fmt.Errorf("expected 'to' in for at pos %d", p.cur.Pos)
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	endExpr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.cur.Typ != T_LBR {
		return nil, fmt.Errorf("expected '{' after for at pos %d", p.cur.Pos)
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	body := []Stmt{}
	for p.cur.Typ != T_RBR {
		if p.cur.Typ == T_EOF {
			return nil, fmt.Errorf("unexpected EOF in for body")
		}
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		if s != nil {
			body = append(body, s)
		}
	}
	// consume '}'
	if err := p.next(); err != nil {
		return nil, err
	}
	return &ForStmt{VarName: varName, Start: startExpr, End: endExpr, Body: body}, nil
}

func (p *Parser) parseIf() (Stmt, error) {
	if err := p.expect(K_IF); err != nil {
		return nil, err
	}
	cond, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	if p.cur.Typ != T_LBR {
		return nil, fmt.Errorf("expected '{' after if at pos %d", p.cur.Pos)
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	thenBody := []Stmt{}
	for p.cur.Typ != T_RBR {
		if p.cur.Typ == T_EOF {
			return nil, fmt.Errorf("unexpected EOF in if body")
		}
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		if s != nil {
			thenBody = append(thenBody, s)
		}
	}
	if err := p.next(); err != nil {
		return nil, err
	}
	var elseBody []Stmt
	if p.cur.Typ == K_ELSE {
		if err := p.next(); err != nil {
			return nil, err
		}
		if p.cur.Typ != T_LBR {
			return nil, fmt.Errorf("expected '{' after else at pos %d", p.cur.Pos)
		}
		if err := p.next(); err != nil {
			return nil, err
		}
		elseBody = []Stmt{}
		for p.cur.Typ != T_RBR {
			if p.cur.Typ == T_EOF {
				return nil, fmt.Errorf("unexpected EOF in else body")
			}
			s, err := p.parseStmt()
			if err != nil {
				return nil, err
			}
			if s != nil {
				elseBody = append(elseBody, s)
			}
		}
		if err := p.next(); err != nil {
			return nil, err
		}
	}
	return &IfStmt{Cond: cond, Then: thenBody, Else: elseBody}, nil
}

// Expressions: implement precedence:
// expression ::= term { (+|-) term }
// term ::= factor { (*|/) factor }
// factor ::= NUMBER | ID | '(' expression ')'

func (p *Parser) parseExpr() (Expr, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.cur.Typ == T_PLUS || p.cur.Typ == T_MINUS {
		op := p.cur.Typ
		if err := p.next(); err != nil {
			return nil, err
		}
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = &BinOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseTerm() (Expr, error) {
	left, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	for p.cur.Typ == T_MUL || p.cur.Typ == T_DIV {
		op := p.cur.Typ
		if err := p.next(); err != nil {
			return nil, err
		}
		right, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		left = &BinOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseFactor() (Expr, error) {
	switch p.cur.Typ {
	case T_NUM:
		v, err := strconv.Atoi(p.cur.Value)
		if err != nil {
			return nil, err
		}
		if err := p.next(); err != nil {
			return nil, err
		}
		return &NumLit{Val: v}, nil
	case T_ID:
		name := p.cur.Value
		if err := p.next(); err != nil {
			return nil, err
		}
		return &VarRef{Name: name}, nil
	case T_LP:
		if err := p.next(); err != nil {
			return nil, err
		}
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.cur.Typ != T_RP {
			return nil, fmt.Errorf("expected ')' at pos %d", p.cur.Pos)
		}
		if err := p.next(); err != nil {
			return nil, err
		}
		return e, nil
	default:
		return nil, fmt.Errorf("unexpected token in factor: %s at pos %d", p.cur.Typ, p.cur.Pos)
	}
}

func (p *Parser) parseComparison() (Expr, error) {
	left, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	switch p.cur.Typ {
	case T_LT, T_GT, T_EQ, T_NEQ, T_LE, T_GE:
		op := p.cur.Typ
		if err := p.next(); err != nil {
			return nil, err
		}
		right, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &BinOp{Op: op, Left: left, Right: right}, nil
	default:
		return nil, fmt.Errorf("expected comparison operator at pos %d", p.cur.Pos)
	}
}

// ---------------- Interpreter / Runtime ----------------

type Runtime struct {
	vars map[string]int
	in   *bufio.Reader
	out  io.Writer
}

func NewRuntime(r io.Reader, w io.Writer) *Runtime {
	return &Runtime{
		vars: make(map[string]int),
		in:   bufio.NewReader(r),
		out:  w,
	}
}

func (rt *Runtime) evalExpr(e Expr) (int, error) {
	switch v := e.(type) {
	case *NumLit:
		return v.Val, nil
	case *VarRef:
		val, ok := rt.vars[v.Name]
		if !ok {
			return 0, nil // undefined vars -> 0 (like prior impl)
		}
		return val, nil
	case *BinOp:
		// arithmetic or comparison (comparison returns 1 for true, 0 for false when used as expr)
		switch v.Op {
		case T_PLUS, T_MINUS, T_MUL, T_DIV:
			l, err := rt.evalExpr(v.Left)
			if err != nil {
				return 0, err
			}
			r, err := rt.evalExpr(v.Right)
			if err != nil {
				return 0, err
			}
			switch v.Op {
			case T_PLUS:
				return l + r, nil
			case T_MINUS:
				return l - r, nil
			case T_MUL:
				return l * r, nil
			case T_DIV:
				if r == 0 {
					return 0, fmt.Errorf("division by zero")
				}
				return l / r, nil
			}
		case T_LT, T_GT, T_EQ, T_NEQ, T_LE, T_GE:
			// caller probably expects boolean; we return 1 for true, 0 for false
			l, err := rt.evalExpr(v.Left)
			if err != nil {
				return 0, err
			}
			r, err := rt.evalExpr(v.Right)
			if err != nil {
				return 0, err
			}
			switch v.Op {
			case T_LT:
				if l < r { return 1, nil }
				return 0, nil
			case T_GT:
				if l > r { return 1, nil }
				return 0, nil
			case T_EQ:
				if l == r { return 1, nil }
				return 0, nil
			case T_NEQ:
				if l != r { return 1, nil }
				return 0, nil
			case T_LE:
				if l <= r { return 1, nil }
				return 0, nil
			case T_GE:
				if l >= r { return 1, nil }
				return 0, nil
			}
		}
		return 0, fmt.Errorf("unknown binary op %s", v.Op)
	default:
		return 0, fmt.Errorf("unknown expr node")
	}
}

func (rt *Runtime) evalBool(e Expr) (bool, error) {
	switch v := e.(type) {
	case *BinOp:
		switch v.Op {
		case T_LT, T_GT, T_EQ, T_NEQ, T_LE, T_GE:
			l, err := rt.evalExpr(v.Left)
			if err != nil { return false, err }
			r, err := rt.evalExpr(v.Right)
			if err != nil { return false, err }
			switch v.Op {
			case T_LT: return l < r, nil
			case T_GT: return l > r, nil
			case T_EQ: return l == r, nil
			case T_NEQ: return l != r, nil
			case T_LE: return l <= r, nil
			case T_GE: return l >= r, nil
			}
		default:
			// treat non-comparison as truthy when non-zero
			val, err := rt.evalExpr(e)
			if err != nil { return false, err }
			return val != 0, nil
		}
	default:
		val, err := rt.evalExpr(e)
		if err != nil { return false, err }
		return val != 0, nil
	}
	return false, fmt.Errorf("could not evaluate boolean")
}

func (rt *Runtime) execStmts(stmts []Stmt) error {
	for _, s := range stmts {
		if err := rt.execStmt(s); err != nil {
			return err
		}
	}
	return nil
}

func (rt *Runtime) execStmt(s Stmt) error {
	switch st := s.(type) {
	case *PrintStmt:
		var outParts []string
		for _, it := range st.Items {
			switch v := it.(type) {
			case *StrLit:
				outParts = append(outParts, v.Val)
			case Expr:
				val, err := rt.evalExpr(v)
				if err != nil {
					return err
				}
				outParts = append(outParts, strconv.Itoa(val))
			default:
				return fmt.Errorf("unknown print item")
			}
		}
		_, err := fmt.Fprintln(rt.out, strings.Join(outParts, ""))
		return err
	case *ScanStmt:
		// read an integer from stdin
		for {
			line, err := rt.in.ReadString('\n')
			if err != nil && err != io.EOF {
				return fmt.Errorf("scan error: %v", err)
			}
			line = strings.TrimSpace(line)
			if line == "" {
				if err == io.EOF {
					return fmt.Errorf("scan: no input available")
				}
				// try again
				continue
			}
			num, err := strconv.Atoi(line)
			if err != nil {
				// print prompt? per spec just ask again
				fmt.Fprintln(rt.out, "Invalid int, try again")
				if err == io.EOF {
					return fmt.Errorf("scan: no input available")
				}
				continue
			}
			rt.vars[st.Name] = num
			break
		}
		return nil
	case *AssignStmt:
		val, err := rt.evalExpr(st.Expr)
		if err != nil {
			return err
		}
		rt.vars[st.Name] = val
		return nil
	case *ForStmt:
		startVal, err := rt.evalExpr(st.Start)
		if err != nil { return err }
		endVal, err := rt.evalExpr(st.End)
		if err != nil { return err }
		rt.vars[st.VarName] = startVal
		// Per spec: exit when var >= target. So run while var < target.
		for {
			curv := rt.vars[st.VarName]
			if curv >= endVal {
				break
			}
			// execute body
			if err := rt.execStmts(st.Body); err != nil {
				return err
			}
			// increment
			rt.vars[st.VarName] = rt.vars[st.VarName] + 1
		}
		return nil
	case *IfStmt:
		b, err := rt.evalBool(st.Cond)
		if err != nil { return err }
		if b {
			return rt.execStmts(st.Then)
		}
		if st.Else != nil {
			return rt.execStmts(st.Else)
		}
		return nil
	default:
		return fmt.Errorf("unknown statement type")
	}
}

// ---------------- Main / Entrypoint ----------------

func usageAndExit() {
	fmt.Fprintf(os.Stderr, "Usage: cbas [file]\nIf no file is given, program is read from stdin.\n")
	os.Exit(2)
}

func main() {
	var src string
	if len(os.Args) >= 2 {
		filename := os.Args[1]
		data, err := os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot read file: %v\n", err)
			os.Exit(1)
		}
		src = string(data)
	} else {
		// read from stdin
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			fmt.Println("Enter CBAS program; finish with Ctrl-D (Unix) / Ctrl-Z (Windows):")
		}
		all, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading stdin: %v\n", err)
			os.Exit(1)
		}
		src = string(all)
	}

	parser, err := NewParser(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lexer error: %v\n", err)
		os.Exit(1)
	}
	stmts, err := parser.parseProgram()
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse error: %v\n", err)
		os.Exit(1)
	}
	rt := NewRuntime(os.Stdin, os.Stdout)
	if err := rt.execStmts(stmts); err != nil {
		fmt.Fprintf(os.Stderr, "runtime error: %v\n", err)
		os.Exit(1)
	}
}
