package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Transition представляет одно правило перехода
type Transition struct {
	FromState  int
	Symbol     string // теперь string, а не byte — чтобы поддерживать ε
	ToState    int
	IsTerminal bool
}

// FiniteStateMachine представляет конечный автомат
type FiniteStateMachine struct {
	transitions     []Transition
	states          map[int]bool
	finalStates     map[int]bool
	alphabet        map[string]bool
	initialState    int
	isDeterministic bool
	hasHangs        bool
}

// === Создание автомата ===
func NewFiniteStateMachine() *FiniteStateMachine {
	return &FiniteStateMachine{
		transitions:  make([]Transition, 0),
		states:       make(map[int]bool),
		finalStates:  make(map[int]bool),
		alphabet:     make(map[string]bool),
		initialState: 0,
	}
}

// === Парсинг строки перехода ===
func (fsm *FiniteStateMachine) ParseTransitionLine(line string) error {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}

	if line[0] != 'q' && line[0] != 'Q' {
		return fmt.Errorf("line must begin with 'q': %s", line)
	}

	commaPos := strings.Index(line, ",")
	if commaPos == -1 {
		return fmt.Errorf("missing comma: %s", line)
	}

	fromStateStr := line[1:commaPos]
	fromState, err := strconv.Atoi(fromStateStr)
	if err != nil {
		return fmt.Errorf("invalid state number: %s", fromStateStr)
	}

	// символ может быть пустым (ε)
	equalPos := strings.Index(line, "=")
	if equalPos == -1 {
		return fmt.Errorf("missing '=': %s", line)
	}
	symbol := strings.TrimSpace(line[commaPos+1 : equalPos])
	if symbol == "" || symbol == "ε" || symbol == "e" {
		symbol = "ε"
	}

	destPart := line[equalPos+1:]
	if len(destPart) < 2 {
		return fmt.Errorf("invalid destination: %s", destPart)
	}

	isFinal := destPart[0] == 'f' || destPart[0] == 'F'
	toState, err := strconv.Atoi(destPart[1:])
	if err != nil {
		return fmt.Errorf("invalid destination number: %s", destPart)
	}

	// добавляем переход
	fsm.transitions = append(fsm.transitions, Transition{
		FromState:  fromState,
		Symbol:     symbol,
		ToState:    toState,
		IsTerminal: isFinal,
	})
	fsm.states[fromState] = true
	fsm.states[toState] = true
	if isFinal {
		fsm.finalStates[toState] = true
	}
	if symbol != "ε" {
		fsm.alphabet[symbol] = true
	}

	return nil
}

// === Чтение автомата из файла ===
func (fsm *FiniteStateMachine) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if err := fsm.ParseTransitionLine(line); err != nil {
			return fmt.Errorf("line %d: %v", lineNum, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}

	fsm.removeEpsilonTransitions() // 🧩 удаляем ε-переходы перед анализом
	fsm.AnalyzeAutomaton()
	return nil
}

// === Удаление ε-переходов ===
func (fsm *FiniteStateMachine) removeEpsilonTransitions() {
	// Для каждого состояния — вычисляем ε-замыкание
	epsClosure := make(map[int]map[int]bool)
	for state := range fsm.states {
		epsClosure[state] = fsm.computeEpsilonClosure(state)
	}

	newTransitions := []Transition{}
	// создаём новые переходы без ε
	for from := range fsm.states {
		for _, tr := range fsm.transitions {
			if tr.Symbol == "ε" {
				continue
			}
			for s := range epsClosure[from] {
				if tr.FromState == s {
					for t := range epsClosure[tr.ToState] {
						newTransitions = append(newTransitions, Transition{
							FromState:  from,
							Symbol:     tr.Symbol,
							ToState:    t,
							IsTerminal: fsm.finalStates[t],
						})
					}
				}
			}
		}
	}

	// обновляем конечные состояния: если из начального ε-переходом можно попасть в финал
	for s := range fsm.states {
		for f := range epsClosure[s] {
			if fsm.finalStates[f] {
				fsm.finalStates[s] = true
			}
		}
	}

	fsm.transitions = newTransitions
}

// === ε-замыкание (все состояния достижимые по ε) ===
func (fsm *FiniteStateMachine) computeEpsilonClosure(state int) map[int]bool {
	closure := map[int]bool{state: true}
	queue := []int{state}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		for _, tr := range fsm.transitions {
			if tr.FromState == s && tr.Symbol == "ε" && !closure[tr.ToState] {
				closure[tr.ToState] = true
				queue = append(queue, tr.ToState)
			}
		}
	}
	return closure
}

// === Проверка детерминированности ===
func (fsm *FiniteStateMachine) checkDeterminism() bool {
	m := make(map[string]bool)
	for _, t := range fsm.transitions {
		if t.Symbol == "ε" {
			return false
		}
		key := fmt.Sprintf("%d-%s", t.FromState, t.Symbol)
		if m[key] {
			return false
		}
		m[key] = true
	}
	return true
}

// === Анализ автомата ===
func (fsm *FiniteStateMachine) AnalyzeAutomaton() {
	fsm.isDeterministic = fsm.checkDeterminism()
}

// === Вывод переходов ===
func (fsm *FiniteStateMachine) PrintTransitions() {
	sort.Slice(fsm.transitions, func(i, j int) bool {
		if fsm.transitions[i].FromState != fsm.transitions[j].FromState {
			return fsm.transitions[i].FromState < fsm.transitions[j].FromState
		}
		return fsm.transitions[i].Symbol < fsm.transitions[j].Symbol
	})
	for _, t := range fsm.transitions {
		stateType := "q"
		if t.IsTerminal {
			stateType = "f"
		}
		fmt.Printf("q%d,%s=%s%d\n", t.FromState, t.Symbol, stateType, t.ToState)
	}
}

// === Главная функция ===
func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run fsm.go <filename>")
		return
	}
	fsm := NewFiniteStateMachine()
	if err := fsm.LoadFromFile(os.Args[1]); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Transitions after ε-removal:")
	fsm.PrintTransitions()
}
