package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var tagNameRe = regexp.MustCompile(`^\s*([a-zA-Z0-9]+)`) 
var attrRe = regexp.MustCompile(`([a-zA-Z0-9-:]+)\s*=\s*"([^"]*)"`)

// ANSI escape-последовательности для форматирования в консоли.
const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiItalic  = "\033[3m"
	ansiUnderline = "\033[4m"
)

// Tag описывает открытый тег в стеке
type Tag struct {
	Name string
	Attrs map[string]string
}

// Processor хранит состояние парсинга и вывода
type Processor struct {
	r io.RuneReader
	stack []Tag
	out *bufio.Writer
	line int
	col  int
	errors []string
	// Для нумерованных списков — стек счётчиков
	olCounters []int
	// последний текстовый контекст (нужно для корректных отступов)
	justInsertedBlock bool
}

func NewProcessor(r io.Reader, out io.Writer) *Processor {
	return &Processor{
		r: bufio.NewReader(r),
		out: bufio.NewWriter(out),
		line: 1,
		col: 0,
	}
}

func (p *Processor) push(t Tag) {
	p.stack = append(p.stack, t)
	if t.Name == "ol" {
		p.olCounters = append(p.olCounters, 0)
	}
}

func (p *Processor) pop() (Tag, error) {
	if len(p.stack) == 0 {
		return Tag{}, errors.New("stack underflow: closing tag with no opener")
	}
	last := p.stack[len(p.stack)-1]
	p.stack = p.stack[:len(p.stack)-1]
	if last.Name == "ol" && len(p.olCounters) > 0 {
		p.olCounters = p.olCounters[:len(p.olCounters)-1]
	}
	return last, nil
}

func (p *Processor) peek() *Tag {
	if len(p.stack) == 0 { return nil }
	return &p.stack[len(p.stack)-1]
}

func (p *Processor) addError(msg string) {
	p.errors = append(p.errors, fmt.Sprintf("line %d col %d: %s", p.line, p.col, msg))
}

// readUntil reads runes until delim (exclusive) and returns the collected string.
func (p *Processor) readUntil(delim rune) (string, error) {
	var sb strings.Builder
	for {
		r, _, err := p.r.ReadRune()
		if err != nil { return sb.String(), err }
		if r == delim { break }
		sb.WriteRune(r)
		if r == '\n' { p.line++; p.col = 0 } else { p.col++ }
	}
	return sb.String(), nil
}

// parseTagContent разбирает текст внутри <> без <> и возвращает (isClosing, name, attrsMap, selfClosing, err)
func parseTagContent(s string) (bool, string, map[string]string, bool, error) {
	s = strings.TrimSpace(s)
	if s == "" { return false, "", nil, false, errors.New("empty tag") }
	isClosing := false
	if strings.HasPrefix(s, "/") {
		isClosing = true
		s = strings.TrimSpace(s[1:])
	}
	selfClosing := false
	if strings.HasSuffix(s, "/") {
		selfClosing = true
		s = strings.TrimSpace(s[:len(s)-1])
	}
	m := tagNameRe.FindStringSubmatch(s)
	if m == nil { return false, "", nil, false, errors.New("invalid tag name") }
	name := strings.ToLower(m[1])
	attrs := make(map[string]string)
	// найти атрибуты вида key="value"
	for _, sm := range attrRe.FindAllStringSubmatch(s, -1) {
		attrs[strings.ToLower(sm[1])] = sm[2]
	}
	return isClosing, name, attrs, selfClosing, nil
}

func (p *Processor) applyStartTag(name string, attrs map[string]string, selfClosing bool) {
	switch name {
	case "br":
		p.writeRaw("\n")
		p.justInsertedBlock = true
	case "p":
		p.writeRaw("\n")
		p.justInsertedBlock = true
		if !selfClosing { p.push(Tag{Name:name, Attrs:attrs}) }
	case "h1","h2","h3","h4","h5","h6":
		lvl := 1
		fmt.Sscanf(name, "h%d", &lvl)
		p.writeRaw("\n")
		p.writeRaw(ansiBold + ansiUnderline)
		p.justInsertedBlock = true
		if !selfClosing { p.push(Tag{Name:name, Attrs:attrs}) }
	case "b","strong","i","em","u","a","ul","ol","li":
		p.push(Tag{Name:name, Attrs:attrs})
		if name == "li" {
			parent := p.peekParent()
			if parent == "ol" {
				// инкремент счётчика вершины ol
				if len(p.olCounters) > 0 {
					p.olCounters[len(p.olCounters)-1]++
				}
			}
		}
	default:
		// неизвестный тег — добавляем в стек, но с предупреждением
		p.addError("Unknown tag <" + name + "> — ignored but tracked")
		p.push(Tag{Name:name, Attrs:attrs})
	}
}

func (p *Processor) applyEndTag(name string) {
	if len(p.stack) == 0 {
		p.addError("closing tag </" + name + "> without opener")
		return
	}
	// pop until matching tag or stack empty
	for i := len(p.stack)-1; i >= 0; i-- {
		if p.stack[i].Name == name {
			// pop all above including this
			for j := len(p.stack)-1; j >= i; j-- {
				p.stack = p.stack[:len(p.stack)-1]
				if j == i { break }
			}
			// special formatting termination
			if strings.HasPrefix(name, "h") {
				p.writeRaw(ansiReset + "\n")
			}
			return
		}
	}
	// if not found
	p.addError("mismatched closing tag </" + name + "> — no matching opener")
}

func (p *Processor) peekParent() string {
	if len(p.stack) < 1 { return "" }
	return p.stack[len(p.stack)-1].Name
}

func (p *Processor) writeRaw(s string) {
	p.out.WriteString(s)
}

// writeText выводит текст с учётом текущих стилей
func (p *Processor) writeText(s string) {
	// collapse multiple whitespace into single spaces respecting newlines
	s = normalizeText(s)
	if s == "" { return }
	// determine active styles
	bold := false
	italic := false
	underline := false
	link := ""
	for _, t := range p.stack {
		switch t.Name {
		case "b","strong": bold = true
		case "i","em": italic = true
		case "u": underline = true
		case "a": if href, ok := t.Attrs["href"]; ok { link = href }
		}
	}
	// heading handling — if inside h1-h6 we uppercase the line
	isHeading := false
	for _, t := range p.stack {
		if strings.HasPrefix(t.Name, "h") { isHeading = true; break }
	}
	if isHeading {
		s = strings.ToUpper(s)
	}
	// apply ansi
	var prefix, suffix string
	if bold { prefix += ansiBold; suffix = ansiReset + suffix }
	if italic { prefix += ansiItalic; suffix = ansiReset + suffix }
	if underline { prefix += ansiUnderline; suffix = ansiReset + suffix }
	// special handling for lists
	if p.peekParent() == "li" {
		parent := ""
		if len(p.stack) >= 2 { parent = p.stack[len(p.stack)-2].Name }
		indent := strings.Repeat("  ", p.countListDepth())
		if parent == "ul" {
			p.writeRaw(indent + "- " + prefix + s + suffix + "\n")
			return
		} else if parent == "ol" {
			num := 1
			if len(p.olCounters) > 0 { num = p.olCounters[len(p.olCounters)-1] }
			p.writeRaw(indent + strconv.Itoa(num) + ". " + prefix + s + suffix + "\n")
			return
		}
	}
	// normal text
	p.writeRaw(prefix + s + suffix)
	if link != "" {
		p.writeRaw(" (" + link + ")")
	}
}

func (p *Processor) countListDepth() int {
	cnt := 0
	for _, t := range p.stack {
		if t.Name == "ul" || t.Name == "ol" { cnt++ }
	}
	return cnt-1 // because li itself may be on the stack
}

func normalizeText(s string) string {
	// collapse runs of spaces and tabs into a single space, keep newlines
	s = strings.ReplaceAll(s, "\t", " ")
	// replace multiple spaces/newlines with single ones but preserve single newlines
	// first trim
	s = strings.Trim(s, " \n\t")
	// collapse internal spaces
	parts := strings.Fields(s)
	return strings.Join(parts, " ")
}

func (p *Processor) Parse() {
	for {
		r, _, err := p.r.ReadRune()
		if err == io.EOF { break }
		if err != nil { p.addError("read error: " + err.Error()); break }
		if r == '<' {
			// read until '>'
			content, err := p.readUntil('>')
			if err != nil {
				p.addError("unexpected EOF inside tag")
				break
			}
			isClosing, name, attrs, selfClosing, perr := parseTagContent(content)
			if perr != nil {
				p.addError("tag parse error: " + perr.Error())
				continue
			}
			if isClosing {
				p.applyEndTag(name)
			} else {
				p.applyStartTag(name, attrs, selfClosing)
				if selfClosing {
					// immediate end
					// nothing to do for now
				}
			}
		} else {
			// read text until next '<' (we already have one rune read)
			var sb strings.Builder
			sb.WriteRune(r)
			for {
				r2, _, err := p.r.ReadRune()
				if err != nil { if err == io.EOF { break } ; p.addError("read error: " + err.Error()); break }
				if r2 == '<' {
					// unread for next loop (we cannot unread on io.RuneReader), so we'll use a trick: create a new reader that begins with '<' + rest.
					// Simpler approach: use a small buffer by casting to *bufio.Reader and UnreadRune
					if br, ok := p.r.(*bufio.Reader); ok {
						br.UnreadRune()
					} else {
						// cannot unread: continue — this is unlikely as our Reader is bufio.Reader
					}
					break
				}
				sb.WriteRune(r2)
			}
			p.writeText(sb.String())
		}
		if r == '\n' { p.line++; p.col = 0 } else { p.col++ }
	}
	// after reading all input, check stack
	if len(p.stack) > 0 {
		for i := len(p.stack)-1; i >= 0; i-- {
			p.addError("unclosed tag <" + p.stack[i].Name + "> at EOF")
		}
	}
	p.out.Flush()
	// print errors if any
	if len(p.errors) > 0 {
		errOut := os.Stderr
		w := bufio.NewWriter(errOut)
		w.WriteString("\nErrors:\n")
		for _, e := range p.errors { w.WriteString(" - "+e+"\n") }
		w.Flush()
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: html_processor <file.html>")
		os.Exit(1)
	}
	fname := os.Args[1]
	f, err := os.Open(fname)
	if err != nil { fmt.Fprintln(os.Stderr, "cannot open file:", err); os.Exit(2) }
	defer f.Close()

	p := NewProcessor(f, os.Stdout)
	p.Parse()
}
