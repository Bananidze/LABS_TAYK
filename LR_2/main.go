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
	FromState     int
	Symbol        byte
	ToState       int
	IsTerminal    bool
	OriginalState string // Для отслеживания исходных состояний при детерминировании
}

// FiniteStateMachine представляет конечный автомат
type FiniteStateMachine struct {
	transitions   []Transition
	states        map[int]bool
	finalStates   map[int]bool
	alphabet      map[byte]bool
	initialState  int
	isDeterministic bool
	hasHangs      bool
}

// NewFiniteStateMachine создает новый автомат
func NewFiniteStateMachine() *FiniteStateMachine {
	return &FiniteStateMachine{
		transitions:  make([]Transition, 0),
		states:       make(map[int]bool),
		finalStates:  make(map[int]bool),
		alphabet:     make(map[byte]bool),
		initialState: 0,
	}
}

// ParseTransitionLine парсит строку с переходом
func (fsm *FiniteStateMachine) ParseTransitionLine(line string) error {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil // Пропускаем пустые строки
	}

	// Проверяем формат: q<N>,<C>=<q|f><N>
	if line[0] != 'q' && line[0] != 'Q' {
		return fmt.Errorf("line must begin with 'q' letter: %s", line)
	}

	// Находим запятую
	commaPos := strings.Index(line, ",")
	if commaPos == -1 {
		return fmt.Errorf("there is no comma: %s", line)
	}

	// Извлекаем номер исходного состояния
	fromStateStr := line[1:commaPos]
	fromState, err := strconv.Atoi(fromStateStr)
	if err != nil || fromState < 0 {
		return fmt.Errorf("invalid from state number: %s", fromStateStr)
	}

	// Проверяем символ
	if commaPos+1 >= len(line) {
		return fmt.Errorf("missing symbol after comma: %s", line)
	}
	symbol := line[commaPos+1]

	// Находим знак равенства
	equalPos := strings.Index(line, "=")
	if equalPos == -1 || equalPos <= commaPos {
		return fmt.Errorf("expected '=' sign: %s", line)
	}

	// Проверяем тип состояния назначения (q или f)
	if equalPos+1 >= len(line) {
		return fmt.Errorf("missing destination state: %s", line)
	}

	isTerminal := false
	switch line[equalPos+1] {
	case 'q', 'Q':
		isTerminal = false
	case 'f', 'F':
		isTerminal = true
	default:
		return fmt.Errorf("next state must begin with 'q' or 'f' letter: %s", line)
	}

	// Извлекаем номер состояния назначения
	toStateStr := line[equalPos+2:]
	toState, err := strconv.Atoi(toStateStr)
	if err != nil || toState < 0 {
		return fmt.Errorf("invalid to state number: %s", toStateStr)
	}

	// Добавляем переход
	transition := Transition{
		FromState:     fromState,
		Symbol:        symbol,
		ToState:       toState,
		IsTerminal:    isTerminal,
		OriginalState: fmt.Sprintf("q%d", toState),
	}

	fsm.transitions = append(fsm.transitions, transition)
	fsm.states[fromState] = true
	fsm.states[toState] = true
	fsm.alphabet[symbol] = true

	if isTerminal {
		fsm.finalStates[toState] = true
	}

	return nil
}

// LoadFromFile загружает автомат из файла
func (fsm *FiniteStateMachine) LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("cannot open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		err := fsm.ParseTransitionLine(line)
		if err != nil {
			return fmt.Errorf("line %d: %v", lineNumber, err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	// Проверяем базовые условия
	if len(fsm.transitions) == 0 {
		return fmt.Errorf("automaton is empty")
	}

	if !fsm.states[0] {
		return fmt.Errorf("there is no initial state q0")
	}

	if len(fsm.finalStates) == 0 {
		return fmt.Errorf("there is no final state")
	}

	// Анализируем автомат
	fsm.AnalyzeAutomaton()

	return nil
}

// AnalyzeAutomaton анализирует свойства автомата
func (fsm *FiniteStateMachine) AnalyzeAutomaton() {
	fsm.isDeterministic = fsm.checkDeterminism()
	fsm.hasHangs = fsm.checkHangingStates()
}

// checkDeterminism проверяет детерминированность автомата
func (fsm *FiniteStateMachine) checkDeterminism() bool {
	stateSymbolMap := make(map[string]bool)

	for _, trans := range fsm.transitions {
		key := fmt.Sprintf("%d-%c", trans.FromState, trans.Symbol)
		if stateSymbolMap[key] {
			return false // Нашли неоднозначность
		}
		stateSymbolMap[key] = true
	}

	return true
}

// checkHangingStates проверяет наличие висячих состояний
func (fsm *FiniteStateMachine) checkHangingStates() bool {
	reachable := make(map[int]bool)
	reachable[0] = true // Начальное состояние всегда достижимо

	// Находим все достижимые состояния
	changed := true
	for changed {
		changed = false
		for _, trans := range fsm.transitions {
			if reachable[trans.FromState] && !reachable[trans.ToState] {
				reachable[trans.ToState] = true
				changed = true
			}
		}
	}

	// Проверяем, все ли состояния достижимы
	for state := range fsm.states {
		if !reachable[state] {
			return true
		}
	}

	return false
}

// ProcessString обрабатывает строку автоматом
func (fsm *FiniteStateMachine) ProcessString(input string) (bool, int) {
	if !fsm.isDeterministic || fsm.hasHangs {
		return false, -1
	}

	currentState := 0

	for i := 0; i < len(input); i++ {
		symbol := input[i]
		found := false

		for _, trans := range fsm.transitions {
			if trans.FromState == currentState && trans.Symbol == symbol {
				currentState = trans.ToState
				found = true
				break
			}
		}

		if !found {
			return false, i // Ошибка на позиции i
		}

		// Проверяем, не достигли ли конечного состояния
		if fsm.finalStates[currentState] {
			if i == len(input)-1 {
				return true, -1 // Успешное завершение
			}
			return false, i + 1 // Преждевременное завершение
		}
	}

	// Проверяем, находимся ли в конечном состоянии после обработки всей строки
	if fsm.finalStates[currentState] {
		return true, -1
	}

	return false, len(input)
}

// ConvertToDFA преобразует НКА в ДКА
func (fsm *FiniteStateMachine) ConvertToDFA() *FiniteStateMachine {
	if fsm.isDeterministic {
		return fsm
	}

	dfa := NewFiniteStateMachine()
	
	// Начальное состояние ДКА - множество {0}
	initialSet := map[int]bool{0: true}
	stateSets := []map[int]bool{initialSet}
	stateNames := map[string]int{setToString(initialSet): 0}
	nextStateID := 1

	processed := make(map[string]bool)
	processed[setToString(initialSet)] = true

	// Очередь для обработки состояний
	queue := []map[int]bool{initialSet}

	for len(queue) > 0 {
		currentSet := queue[0]
		queue = queue[1:]
		currentStateName := stateNames[setToString(currentSet)]

		// Для каждого символа алфавита
		for symbol := range fsm.alphabet {
			nextSet := make(map[int]bool)

			// Находим все состояния, достижимые из текущего множества по символу
			for state := range currentSet {
				for _, trans := range fsm.transitions {
					if trans.FromState == state && trans.Symbol == symbol {
						nextSet[trans.ToState] = true
					}
				}
			}

			// Если нет переходов по этому символу - пропускаем
			if len(nextSet) == 0 {
				continue
			}

			setStr := setToString(nextSet)
			nextStateName, exists := stateNames[setStr]

			if !exists {
				nextStateName = nextStateID
				stateNames[setStr] = nextStateName
				stateSets = append(stateSets, nextSet)
				queue = append(queue, nextSet)
				nextStateID++
			}

			// Проверяем, является ли следующее состояние конечным
			isTerminal := false
			for state := range nextSet {
				if fsm.finalStates[state] {
					isTerminal = true
					break
				}
			}

			// Добавляем переход в ДКА (только если его еще нет)
			transitionExists := false
			for _, trans := range dfa.transitions {
				if trans.FromState == currentStateName && trans.Symbol == symbol && trans.ToState == nextStateName {
					transitionExists = true
					break
				}
			}

			if !transitionExists {
				dfa.transitions = append(dfa.transitions, Transition{
					FromState:  currentStateName,
					Symbol:     symbol,
					ToState:    nextStateName,
					IsTerminal: isTerminal,
				})

				dfa.states[currentStateName] = true
				dfa.states[nextStateName] = true
				dfa.alphabet[symbol] = true

				if isTerminal {
					dfa.finalStates[nextStateName] = true
				}
			}
		}
	}

	dfa.AnalyzeAutomaton()
	return dfa
}
// setToString преобразует множество состояний в строку
func setToString(states map[int]bool) string {
	stateList := make([]int, 0, len(states))
	for state := range states {
		stateList = append(stateList, state)
	}
	sort.Ints(stateList)
	
	strs := make([]string, len(stateList))
	for i, state := range stateList {
		strs[i] = strconv.Itoa(state)
	}
	return "{" + strings.Join(strs, ",") + "}"
}

// PrintTransitions выводит переходы автомата
func (fsm *FiniteStateMachine) PrintTransitions() {
	// Сортируем переходы для красивого вывода
	sort.Slice(fsm.transitions, func(i, j int) bool {
		if fsm.transitions[i].FromState != fsm.transitions[j].FromState {
			return fsm.transitions[i].FromState < fsm.transitions[j].FromState
		}
		if fsm.transitions[i].Symbol != fsm.transitions[j].Symbol {
			return fsm.transitions[i].Symbol < fsm.transitions[j].Symbol
		}
		return fsm.transitions[i].ToState < fsm.transitions[j].ToState
	})

	for _, trans := range fsm.transitions {
		stateType := "q"
		if trans.IsTerminal {
			stateType = "f"
		}
		fmt.Printf("q%d,%c=%s%d\n", trans.FromState, trans.Symbol, stateType, trans.ToState)
	}
}

// PrintInfo выводит информацию об автомате
func (fsm *FiniteStateMachine) PrintInfo() {
	fmt.Printf("Number of states: %d\n", len(fsm.states))
	fmt.Printf("Number of transitions: %d\n", len(fsm.transitions))
	fmt.Printf("Number of final states: %d\n", len(fsm.finalStates))
	fmt.Printf("Alphabet size: %d\n", len(fsm.alphabet))
	fmt.Printf("Is deterministic: %v\n", fsm.isDeterministic)
	fmt.Printf("Has hanging states: %v\n", fsm.hasHangs)
	fmt.Println("Final states:", fsm.getFinalStatesList())
}

// getFinalStatesList возвращает список конечных состояний
func (fsm *FiniteStateMachine) getFinalStatesList() []int {
	states := make([]int, 0, len(fsm.finalStates))
	for state := range fsm.finalStates {
		states = append(states, state)
	}
	sort.Ints(states)
	return states
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run fsm.go <states_file> <input_string>")
		fmt.Println("Example: go run fsm.go states.txt \"ab\"")
		return
	}

	filename := os.Args[1]
	inputString := os.Args[2]

	// Создаем и загружаем автомат
	fsm := NewFiniteStateMachine()
	err := fsm.LoadFromFile(filename)
	if err != nil {
		fmt.Printf("Error loading automaton: %v\n", err)
		return
	}

	fmt.Println("=== ORIGINAL AUTOMATON ===")
	fsm.PrintInfo()
	fmt.Println("\nTransitions:")
	fsm.PrintTransitions()

	// Обрабатываем строку исходным автоматом
	if fsm.isDeterministic && !fsm.hasHangs {
		result, errorPos := fsm.ProcessString(inputString)
		fmt.Printf("\nString processing result: ")
		if result {
			fmt.Println("ACCEPTED")
		} else {
			fmt.Printf("REJECTED (error at position %d)\n", errorPos)
		}
	} else {
		fmt.Println("\nOriginal automaton cannot process strings (non-deterministic or has hanging states)")
	}

	// Если автомат недетерминированный, преобразуем его
	if !fsm.isDeterministic {
		fmt.Println("\n=== CONVERTING TO DFA ===")
		dfa := fsm.ConvertToDFA()
		dfa.PrintInfo()
		fmt.Println("\nDFA Transitions:")
		dfa.PrintTransitions()

		// Обрабатываем строку ДКА
		result, errorPos := dfa.ProcessString(inputString)
		fmt.Printf("\nDFA string processing result: ")
		if result {
			fmt.Println("ACCEPTED")
		} else {
			fmt.Printf("REJECTED (error at position %d)\n", errorPos)
		}
	}
}