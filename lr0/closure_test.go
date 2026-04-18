// Package lr0 — tests del algoritmo de cerradura LR(0).
package lr0

import (
	"strings"
	"testing"

	"github.com/jonialen/paso1SLR/grammar"
)

// buildGrammar1 construye la gramatica S -> S S + | S S * | a
// y la aumenta. Retorna la gramatica lista para usar en Closure.
func buildGrammar1() *grammar.Grammar {
	g := grammar.New()
	if err := g.AddProduction("S -> S S + | S S * | a"); err != nil {
		panic(err)
	}
	g.Classify()
	g.Augment()
	return g
}

// buildGrammar2 construye la gramatica S -> ( S ) | e
func buildGrammar2() *grammar.Grammar {
	g := grammar.New()
	if err := g.AddProduction("S -> ( S ) | e"); err != nil {
		panic(err)
	}
	g.Classify()
	g.Augment()
	return g
}

// buildGrammar3 construye la gramatica S -> L ; L -> a L | a
func buildGrammar3() *grammar.Grammar {
	g := grammar.New()
	if err := g.AddProduction("S -> L"); err != nil {
		panic(err)
	}
	if err := g.AddProduction("L -> a L | a"); err != nil {
		panic(err)
	}
	g.Classify()
	g.Augment()
	return g
}

// itemsEqual verifica que dos slices de items contengan los mismos items
// (sin importar orden).
func itemsEqual(a, b []Item) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		if !containsItem(b, x) {
			return false
		}
	}
	return true
}

// itemStrings retorna un slice con las representaciones String() de cada item.
func itemStrings(items []Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.String()
	}
	return out
}

// ============================================================
// Gramatica 1: S -> S S + | S S * | a
// ============================================================

// TestClosure_Gram1_Initial: CLOSURE({[S'→·S]}) debe retornar exactamente 4 items.
func TestClosure_Gram1_Initial(t *testing.T) {
	g := buildGrammar1()

	// Item inicial: S' -> · S
	initial := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
	}

	result, _ := Closure(initial, g)

	want := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "*"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 0},
	}

	if len(result) != 4 {
		t.Errorf("Closure tamaño = %d, queria 4\nGot: %v", len(result), itemStrings(result))
		return
	}
	if !itemsEqual(result, want) {
		t.Errorf("Closure items incorrectos.\nGot:  %v\nWant: %v",
			itemStrings(result), itemStrings(want))
	}
}

// TestClosure_Gram1_SSPlus: CLOSURE({[S→S·S+]}) debe retornar 4 items.
func TestClosure_Gram1_SSPlus(t *testing.T) {
	g := buildGrammar1()

	initial := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 1},
	}

	result, _ := Closure(initial, g)

	want := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 1},
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "*"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 0},
	}

	if len(result) != 4 {
		t.Errorf("Closure tamaño = %d, queria 4\nGot: %v", len(result), itemStrings(result))
		return
	}
	if !itemsEqual(result, want) {
		t.Errorf("Closure items incorrectos.\nGot:  %v\nWant: %v",
			itemStrings(result), itemStrings(want))
	}
}

// TestClosure_Gram1_TerminalAfterDot: CLOSURE({[S→SS·+]}) = 1 item (terminal, no expansion).
func TestClosure_Gram1_TerminalAfterDot(t *testing.T) {
	g := buildGrammar1()

	initial := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 2},
	}

	result, _ := Closure(initial, g)

	if len(result) != 1 {
		t.Errorf("Closure tamaño = %d, queria 1 (terminal tras punto no expande)\nGot: %v",
			len(result), itemStrings(result))
	}
}

// TestClosure_Gram1_CompleteItem: CLOSURE({[S→a·]}) = 1 item (completo, no expansion).
func TestClosure_Gram1_CompleteItem(t *testing.T) {
	g := buildGrammar1()

	initial := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 1},
	}

	result, _ := Closure(initial, g)

	if len(result) != 1 {
		t.Errorf("Closure tamaño = %d, queria 1 (item completo no expande)\nGot: %v",
			len(result), itemStrings(result))
	}
}

// ============================================================
// Gramatica 2: S -> ( S ) | e
// ============================================================

// TestClosure_Gram2_Initial: CLOSURE({[S'→·S]}) = 3 items.
func TestClosure_Gram2_Initial(t *testing.T) {
	g := buildGrammar2()

	initial := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
	}

	result, _ := Closure(initial, g)

	want := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"(", "S", ")"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{}}, DotPos: 0},
	}

	if len(result) != 3 {
		t.Errorf("Closure tamaño = %d, queria 3\nGot: %v", len(result), itemStrings(result))
		return
	}
	if !itemsEqual(result, want) {
		t.Errorf("Closure items incorrectos.\nGot:  %v\nWant: %v",
			itemStrings(result), itemStrings(want))
	}
}

// TestClosure_Gram2_OpenParen: CLOSURE({[S→(·S)]}) = 3 items.
func TestClosure_Gram2_OpenParen(t *testing.T) {
	g := buildGrammar2()

	initial := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"(", "S", ")"}}, DotPos: 1},
	}

	result, _ := Closure(initial, g)

	want := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"(", "S", ")"}}, DotPos: 1},
		{Prod: grammar.Production{Head: "S", Body: []string{"(", "S", ")"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{}}, DotPos: 0},
	}

	if len(result) != 3 {
		t.Errorf("Closure tamaño = %d, queria 3\nGot: %v", len(result), itemStrings(result))
		return
	}
	if !itemsEqual(result, want) {
		t.Errorf("Closure items incorrectos.\nGot:  %v\nWant: %v",
			itemStrings(result), itemStrings(want))
	}
}

// ============================================================
// Gramatica 3: S -> L ; L -> a L | a
// ============================================================

// TestClosure_Gram3_Initial: CLOSURE({[S'→·S]}) = 4 items.
func TestClosure_Gram3_Initial(t *testing.T) {
	g := buildGrammar3()

	initial := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
	}

	result, _ := Closure(initial, g)

	want := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"L"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "L", Body: []string{"a", "L"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "L", Body: []string{"a"}}, DotPos: 0},
	}

	if len(result) != 4 {
		t.Errorf("Closure tamaño = %d, queria 4\nGot: %v", len(result), itemStrings(result))
		return
	}
	if !itemsEqual(result, want) {
		t.Errorf("Closure items incorrectos.\nGot:  %v\nWant: %v",
			itemStrings(result), itemStrings(want))
	}
}

// TestClosure_Gram3_SdotL: CLOSURE({[S→·L]}) = 3 items.
func TestClosure_Gram3_SdotL(t *testing.T) {
	g := buildGrammar3()

	initial := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"L"}}, DotPos: 0},
	}

	result, _ := Closure(initial, g)

	if len(result) != 3 {
		t.Errorf("Closure tamaño = %d, queria 3\nGot: %v", len(result), itemStrings(result))
	}
}

// TestClosure_Gram3_LdotAL: CLOSURE({[L→·aL]}) = 1 item (terminal tras punto).
func TestClosure_Gram3_LdotAL(t *testing.T) {
	g := buildGrammar3()

	initial := []Item{
		{Prod: grammar.Production{Head: "L", Body: []string{"a", "L"}}, DotPos: 0},
	}

	result, _ := Closure(initial, g)

	if len(result) != 1 {
		t.Errorf("Closure tamaño = %d, queria 1 (terminal 'a' tras punto)\nGot: %v",
			len(result), itemStrings(result))
	}
}

// ============================================================
// SPEC-2.10: CLOSURE con multiples items iniciales
// ============================================================

// TestClosure_Gram1_MultipleInitialItems: CLOSURE({[S'→·S], [S→a·]}) = 5 items.
// Verifica que:
// - Se incluyen ambos items iniciales.
// - [S'→·S] expande S: agrega [S→·SS+], [S→·SS*], [S→·a].
// - [S→a·] es completo (punto al final): NO genera expansion adicional.
// Total: 5 items distintos.
func TestClosure_Gram1_MultipleInitialItems(t *testing.T) {
	g := buildGrammar1()

	// Dos items iniciales: uno que expande y uno que es completo.
	initial := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 1},
	}

	result, _ := Closure(initial, g)

	want := []Item{
		// Items iniciales.
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 1},
		// Expansiones desde S'→·S (S es NT).
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "*"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 0},
	}

	if len(result) != 5 {
		t.Errorf("Closure tamaño = %d, queria 5\nGot: %v", len(result), itemStrings(result))
		return
	}
	if !itemsEqual(result, want) {
		t.Errorf("Closure items incorrectos.\nGot:  %v\nWant: %v",
			itemStrings(result), itemStrings(want))
	}

	// Verificacion explícita: el item completo [S→a·] ESTA en el resultado.
	completeItem := Item{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 1}
	if !containsItem(result, completeItem) {
		t.Errorf("Closure no contiene el item completo [S→a·]")
	}

	// Verificacion explícita: [S'→·S] ESTA en el resultado.
	sprime := Item{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0}
	if !containsItem(result, sprime) {
		t.Errorf("Closure no contiene el item inicial [S'→·S]")
	}
}

// ============================================================
// Tests de Trace (Task 2.3)
// ============================================================

// TestClosure_Trace_InitialReason: el primer entry del trace tiene Reason con "inicial".
func TestClosure_Trace_InitialReason(t *testing.T) {
	g := buildGrammar1()

	initial := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
	}

	_, trace := Closure(initial, g)

	if len(trace) == 0 {
		t.Fatal("trace vacio, esperaba al menos 1 entrada")
	}
	if !strings.Contains(trace[0].Reason, "inicial") {
		t.Errorf("primer Reason = %q, queria que contuviera %q", trace[0].Reason, "inicial")
	}
}

// TestClosure_Trace_ExpandedReason: items expandidos tienen Reason con el nombre del NT.
func TestClosure_Trace_ExpandedReason(t *testing.T) {
	g := buildGrammar1()

	initial := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
	}

	_, trace := Closure(initial, g)

	// Los entries despues del primero deben mencionar "S" en su Reason.
	for i, entry := range trace[1:] {
		if !strings.Contains(entry.Reason, "S") {
			t.Errorf("trace[%d].Reason = %q, queria que contuviera el NT %q",
				i+1, entry.Reason, "S")
		}
	}
}

// TestClosure_Trace_LengthEqualsItems: len(trace) == len(result).
func TestClosure_Trace_LengthEqualsItems(t *testing.T) {
	g := buildGrammar1()

	initial := []Item{
		{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
	}

	result, trace := Closure(initial, g)

	if len(trace) != len(result) {
		t.Errorf("len(trace) = %d, len(result) = %d, deben ser iguales",
			len(trace), len(result))
	}
}
