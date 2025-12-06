package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// ---------------------- Лексер ----------------------

type TokenType int

const (
	EOF TokenType = iota
	IDENT
	NUMBER
	KW_INT
	KW_BOOL
	KW_VOID
	KW_MAIN
	KW_FOR
	KW_IF
	KW_RETURN
	KW_ENUM
	LPAREN
	RPAREN
	LBRACE
	RBRACE
	SEMICOLON
	ASSIGN
	LT
	GT
	EQ
	NEQ
	COMMA
	UNKNOWN
)

var tokenNames = map[TokenType]string{
	EOF:        "EOF",
	IDENT:      "IDENT",
	NUMBER:     "NUMBER",
	KW_INT:     "int",
	KW_BOOL:    "bool",
	KW_VOID:    "void",
	KW_MAIN:    "main",
	KW_FOR:     "for",
	KW_IF:      "if",
	KW_RETURN:  "return",
	KW_ENUM:    "enum",
	LPAREN:     "(",
	RPAREN:     ")",
	LBRACE:     "{",
	RBRACE:     "}",
	SEMICOLON:  ";",
	ASSIGN:     "=",
	LT:         "<",
	GT:         ">",
	EQ:         "==",
	NEQ:        "!=",
	COMMA:      ",",
	UNKNOWN:    "UNKNOWN",
}

type Pos struct{ Line, Col int }

type Token struct {
	Typ TokenType
	Lit string
	Pos Pos
}

type Lexer struct {
	r     *bufio.Reader
	peek  rune
	line  int
	col   int
	ended bool
}

func NewLexer(r io.Reader) *Lexer {
	lex := &Lexer{r: bufio.NewReader(r), line: 1, col: 0}
	lex.read()
	return lex
}

func (l *Lexer) read() {
	if l.ended {
		l.peek = 0
		return
	}
	ch, _, err := l.r.ReadRune()
	if err == io.EOF {
		l.peek = 0
		l.ended = true
		return
	}
	l.peek = ch
	if ch == '\n' {
		l.line++
		l.col = 0
	} else {
		l.col++
	}
}

func isLetterOrUnderscore(r rune) bool {
	return unicode.IsLetter(r) || r == '_'
}

func (l *Lexer) skipSpaces() {
	for {
		if l.peek == 0 {
			return
		}
		if unicode.IsSpace(l.peek) {
			l.read()
			continue
		}
		// Комментарии //
		if l.peek == '/' {
			next, _, err := l.r.ReadRune()
			if err == nil && next == '/' {
				for l.peek != 0 && l.peek != '\n' {
					l.read()
				}
				if l.peek == '\n' {
					l.read()
				}
				continue
			} else if err == nil {
				_ = l.r.UnreadRune()
			}
		}
		break
	}
}

func (l *Lexer) Next() Token {
	l.skipSpaces()
	pos := Pos{Line: l.line, Col: l.col}
	if l.peek == 0 {
		return Token{Typ: EOF, Lit: "", Pos: pos}
	}

	// двухсимвольные операторы
	if l.peek == '=' {
		firstPos := pos
		l.read()
		next, _, err := l.r.ReadRune()
		if err == nil && next == '=' {
			l.col++
			l.peek = 0
			l.read()
			return Token{Typ: EQ, Lit: "==", Pos: firstPos}
		}
		if err == nil {
			_ = l.r.UnreadRune()
		}
		return Token{Typ: ASSIGN, Lit: "=", Pos: firstPos}
	}

	if l.peek == '!' {
		firstPos := pos
		l.read()
		next, _, err := l.r.ReadRune()
		if err == nil && next == '=' {
			l.col++
			l.peek = 0
			l.read()
			return Token{Typ: NEQ, Lit: "!=", Pos: firstPos}
		}
		if err == nil {
			_ = l.r.UnreadRune()
		}
		return Token{Typ: UNKNOWN, Lit: "!", Pos: firstPos}
	}

	switch l.peek {
	case '(':
		l.read()
		return Token{Typ: LPAREN, Lit: "(", Pos: pos}
	case ')':
		l.read()
		return Token{Typ: RPAREN, Lit: ")", Pos: pos}
	case '{':
		l.read()
		return Token{Typ: LBRACE, Lit: "{", Pos: pos}
	case '}':
		l.read()
		return Token{Typ: RBRACE, Lit: "}", Pos: pos}
	case ';':
		l.read()
		return Token{Typ: SEMICOLON, Lit: ";", Pos: pos}
	case '<':
		l.read()
		return Token{Typ: LT, Lit: "<", Pos: pos}
	case '>':
		l.read()
		return Token{Typ: GT, Lit: ">", Pos: pos}
	case ',':
		l.read()
		return Token{Typ: COMMA, Lit: ",", Pos: pos}
	}

	// идентификатор или ключевое слово
	if isLetterOrUnderscore(l.peek) {
		startPos := pos
		var sb strings.Builder
		for l.peek != 0 && (isLetterOrUnderscore(l.peek)) {
			sb.WriteRune(l.peek)
			l.read()
		}
		lit := sb.String()
		switch lit {
		case "int":
			return Token{KW_INT, lit, startPos}
		case "bool":
			return Token{KW_BOOL, lit, startPos}
		case "void":
			return Token{KW_VOID, lit, startPos}
		case "main":
			return Token{KW_MAIN, lit, startPos}
		case "for":
			return Token{KW_FOR, lit, startPos}
		case "if":
			return Token{KW_IF, lit, startPos}
		case "return":
			return Token{KW_RETURN, lit, startPos}
		case "enum":
			return Token{KW_ENUM, lit, startPos}
		default:
			return Token{IDENT, lit, startPos}
		}
	}

	// число
	if unicode.IsDigit(l.peek) {
		startPos := pos
		var sb strings.Builder
		for l.peek != 0 && unicode.IsDigit(l.peek) {
			sb.WriteRune(l.peek)
			l.read()
		}
		return Token{NUMBER, sb.String(), startPos}
	}

	ch := l.peek
	l.read()
	return Token{UNKNOWN, string(ch), pos}
}

// ---------------------- Парсер ----------------------

type Parser struct {
	lex      *Lexer
	cur      Token
	errors   []string
	errCount int
}

func NewParser(r io.Reader) *Parser {
	p := &Parser{lex: NewLexer(r)}
	p.next()
	return p
}

func (p *Parser) next() { p.cur = p.lex.Next() }

func (p *Parser) errorf(pos Pos, msg string, a ...interface{}) {
	full := fmt.Sprintf("Ошибка (строка %d, столбец %d): %s", pos.Line, pos.Col, fmt.Sprintf(msg, a...))
	p.errors = append(p.errors, full)
	p.errCount++
}

func (p *Parser) expect(t TokenType) bool {
	if p.cur.Typ == t {
		p.next()
		return true
	}
	p.errorf(p.cur.Pos, "ожидался '%s', найден '%s'", tokenNames[t], p.cur.Lit)
	return false
}

// ---------------------- Грамматика ----------------------

// <program>: <type> 'main' '(' ')' '{' <statement> '}'
func (p *Parser) parseProgram() {
	if p.cur.Typ == KW_ENUM {
		p.parseEnumDef()
	}

	if !p.parseType() {
		p.errorf(p.cur.Pos, "вместо типа ожидается 'int'|'bool'|'void'|'enum'")
	}
	p.expect(KW_MAIN)
	p.expect(LPAREN)
	p.expect(RPAREN)
	p.expect(LBRACE)
	p.parseStatements()
	p.expect(RBRACE)
}

// <type>: 'int' | 'bool' | 'void' | 'enum'
func (p *Parser) parseType() bool {
	switch p.cur.Typ {
	case KW_INT, KW_BOOL, KW_VOID:
		p.next()
		return true
	case KW_ENUM:
		p.next()
		if p.cur.Typ == IDENT {
			p.next()
		}
		return true
	default:
		return false
	}
}

// <enum_def>: 'enum' <id> '{' <enum_list> '}'
func (p *Parser) parseEnumDef() {
	p.expect(KW_ENUM)
	if p.cur.Typ == IDENT {
		p.next()
	} else {
		p.errorf(p.cur.Pos, "в enum ожидается имя перечисления")
	}
	if !p.expect(LBRACE) {
		return
	}
	for {
		if p.cur.Typ == RBRACE || p.cur.Typ == EOF {
			break
		}
		if p.cur.Typ != IDENT {
			p.errorf(p.cur.Pos, "в enum ожидается идентификатор")
			break
		}
		p.next()
		if p.cur.Typ == ASSIGN {
			p.next()
			if p.cur.Typ != NUMBER {
				p.errorf(p.cur.Pos, "в enum после '=' ожидается число")
			} else {
				p.next()
			}
		}
		if p.cur.Typ == COMMA {
			p.next()
			continue
		}
		if p.cur.Typ != RBRACE {
			break
		}
	}
	p.expect(RBRACE)
	p.expect(SEMICOLON)
}

// <statement>* — тело функции
func (p *Parser) parseStatements() {
	for p.cur.Typ != RBRACE && p.cur.Typ != EOF {
		p.parseStatement()
	}
}

func (p *Parser) parseStatement() {
	switch p.cur.Typ {
	case KW_INT, KW_BOOL, KW_VOID, KW_ENUM:
		p.parseDeclaration()
		p.expect(SEMICOLON)
	case KW_FOR:
		p.parseFor()
		p.parseStatement()
	case KW_IF:
		p.parseIf()
		p.parseStatement()
	case KW_RETURN:
		p.parseReturn()
	default:
		p.next()
	}
}

// <declaration>: <type> <identifier> [= <number>|<id>]
func (p *Parser) parseDeclaration() {
	p.parseType()
	if p.cur.Typ != IDENT {
		p.errorf(p.cur.Pos, "в декларации ожидается идентификатор")
		return
	}
	p.next()
	if p.cur.Typ == ASSIGN {
		p.next()
		if p.cur.Typ != NUMBER && p.cur.Typ != IDENT {
			p.errorf(p.cur.Pos, "после '=' ожидается идентификатор или число")
		}
		p.next()
	}
}

// Остальные функции (for, if, return) можно оставить как в вашем коде

func (p *Parser) parseFor() {
	p.expect(KW_FOR)
	p.expect(LPAREN)
	p.parseDeclaration()
	p.expect(SEMICOLON)
	p.expect(IDENT)
	p.expect(LT)
	p.expect(IDENT)
	p.expect(SEMICOLON)
	p.expect(RPAREN)
}

func (p *Parser) parseIf() {
	p.expect(KW_IF)
	p.expect(LPAREN)
	p.expect(IDENT)
	p.expect(LT)
	p.expect(IDENT)
	p.expect(RPAREN)
}

func (p *Parser) parseReturn() {
	p.expect(KW_RETURN)
	if p.cur.Typ != NUMBER {
		p.errorf(p.cur.Pos, "после return ожидается число")
	}
	p.next()
	p.expect(SEMICOLON)
}

// ---------------------- main ----------------------

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Использование: %s <файл.c-light>\n", os.Args[0])
		os.Exit(1)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка открытия файла: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	p := NewParser(f)
	p.parseProgram()

	fmt.Printf("Количество обнаруженных ошибок: %d\n", p.errCount)
	if p.errCount > 0 {
		fmt.Println("Сообщения об ошибках:")
		for _, e := range p.errors {
			fmt.Println(e)
		}
	} else {
		fmt.Println("Ошибок не обнаружено.")
	}
}
