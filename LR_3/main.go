package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

// === ОПРЕДЕЛЕНИЯ СТРУКТУР ===

// Production: правило A -> α
type Production struct {
	LHS rune
	RHS string
}

// Grammar: хранит грамматику
type Grammar struct {
	productions map[rune][]string
	nonterms    map[rune]bool
	terms       map[rune]bool
	start       rune
}

// === ЧТЕНИЕ ГРАММАТИКИ ===
func parseGrammar(filename string) (*Grammar, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	g := &Grammar{
		productions: make(map[rune][]string),
		nonterms:    make(map[rune]bool),
		terms:       make(map[rune]bool),
		start:       0,
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		line = strings.ReplaceAll(line, " ", "")
		idx := strings.Index(line, ">")
		if idx == -1 {
			return nil, fmt.Errorf("missing '>' in rule: %s", line)
		}
		lhs := rune(line[0])
		if !unicode.IsUpper(lhs) {
			return nil, fmt.Errorf("LHS must be uppercase, got %c", lhs)
		}
		if g.start == 0 {
			g.start = lhs
		}
		g.nonterms[lhs] = true
		right := line[idx+1:]
		alternatives := strings.Split(right, "|")
		for _, alt := range alternatives {
			if alt == "" || alt == "ε" || alt == "~" || alt == "0" {
				g.productions[lhs] = append(g.productions[lhs], "")
				continue
			}
			for _, r := range alt {
				if unicode.IsUpper(r) {
					g.nonterms[r] = true
				} else {
					g.terms[r] = true
				}
			}
			g.productions[lhs] = append(g.productions[lhs], alt)
		}
	}
	return g, nil
}

// === СТЕКОВЫЕ ОПЕРАЦИИ ===
type Config struct {
	pos   int
	stack string
}

func popTop(stack string) (rune, string, bool) {
	if len(stack) == 0 {
		return 0, "", false
	}
	runes := []rune(stack)
	return runes[len(runes)-1], string(runes[:len(runes)-1]), true
}

func pushString(stack, s string) string {
	for i := len(s) - 1; i >= 0; i-- {
		stack += string(s[i])
	}
	return stack
}

// === ПЕЧАТЬ МНОЖЕСТВ И КОМАНД ===
func printSets(g *Grammar) {
	fmt.Println("\n=== MAGAZINE AUTOMATON ===")
	fmt.Printf("P = { ")
	for t := range g.terms {
		fmt.Printf("%c ", t)
	}
	fmt.Println("}")

	fmt.Printf("Z = { ")
	for nt := range g.nonterms {
		fmt.Printf("%c ", nt)
	}
	for t := range g.terms {
		fmt.Printf("%c ", t)
	}
	fmt.Print("$ }\n")

	fmt.Printf("Σ = { ")
	for t := range g.terms {
		fmt.Printf("%c ", t)
	}
	fmt.Println("}")

	fmt.Println("S = { s0 }")
	fmt.Println("q0 = s0")
	fmt.Println("Z0 = $")
	fmt.Println("F = { s0 }")

	// Команды автомата
	fmt.Println("\nCommands:")
	for nt, rhss := range g.productions {
		for _, rhs := range rhss {
			fmt.Printf("(1) (s0, ε, %c) → (s0, %s)\n", nt, rhs)
		}
	}
	for t := range g.terms {
		fmt.Printf("(2) (s0, %c, %c) → (s0, ε)\n", t, t)
	}
	fmt.Println("(3) (s0, ε, $) → (s0, ε)")
}

// === РАБОТА PDA ===
func accepts(g *Grammar, input string, trace bool) bool {
	const bottom = '$'
	stack := string(bottom) + string(g.start)

	type State struct {
		pos   int
		stack string
	}
	queue := []State{{0, stack}}
	visited := make(map[string]bool)

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if trace {
			fmt.Printf("(%s, %s)\n", input[curr.pos:], curr.stack)
		}

		if curr.pos == len(input) && curr.stack == string(bottom) {
			return true
		}

		top, rest, ok := popTop(curr.stack)
		if !ok {
			continue
		}

		// (1) — разворачиваем нетерминалы
		if unicode.IsUpper(top) {
			for _, rhs := range g.productions[top] {
				newStack := rest
				if rhs != "" {
					newStack = pushString(rest, rhs)
				}
				key := fmt.Sprintf("%d|%s", curr.pos, newStack)
				if !visited[key] {
					visited[key] = true
					queue = append(queue, State{curr.pos, newStack})
				}
			}
		} else {
			// (2) — считываем терминал
			if curr.pos < len(input) && rune(input[curr.pos]) == top {
				newStack := rest
				key := fmt.Sprintf("%d|%s", curr.pos+1, newStack)
				if !visited[key] {
					visited[key] = true
					queue = append(queue, State{curr.pos + 1, newStack})
				}
			}
			// (3) — можно убрать $
			if top == bottom && curr.pos == len(input) {
				queue = append(queue, State{curr.pos, rest})
			}
		}
	}
	return false
}



// === ПЕЧАТЬ ГРАММАТИКИ ===
func printGrammar(g *Grammar) {
	fmt.Println("Grammar productions:")
	for lhs, rhsList := range g.productions {
		fmt.Printf("%c -> ", lhs)
		for i, rhs := range rhsList {
			if i > 0 {
				fmt.Print(" | ")
			}
			if rhs == "" {
				fmt.Print("ε")
			} else {
				fmt.Print(rhs)
			}
		}
		fmt.Println()
	}
	fmt.Printf("Start symbol: %c\n", g.start)
	fmt.Printf("Terminals: ")
	for t := range g.terms {
		fmt.Printf("%c ", t)
	}
	fmt.Println()
	fmt.Printf("Nonterminals: ")
	for nt := range g.nonterms {
		fmt.Printf("%c ", nt)
	}
	fmt.Println()
}

// === MAIN ===
func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <grammar_file> <input_string>")
		return
	}
	filename := os.Args[1]
	input := os.Args[2]

	g, err := parseGrammar(filename)
	if err != nil {
		fmt.Println("Error parsing grammar:", err)
		return
	}

	fmt.Println("=== Parsed grammar ===")
	printGrammar(g)
	printSets(g)

	fmt.Printf("\nTrace for input '%s':\n", input)
	accepted := accepts(g, input, true)

	if accepted {
		fmt.Println("\nResult: ACCEPTED ✅")
	} else {
		fmt.Println("\nResult: REJECTED ❌")
	}
}
