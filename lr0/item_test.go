// Package lr0 contiene los algoritmos de construccion de automatas LR(0).
package lr0

import (
	"strings"
	"testing"

	"github.com/jonialen/paso1SLR/grammar"
)

// --- Helpers de construccion ---

// prodSSPlusSS retorna la produccion S -> S S + para reutilizar en tests.
func prodSSPlus() grammar.Production {
	return grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}
}

// prodSPrimeS retorna la produccion S' -> S.
func prodSPrimeS() grammar.Production {
	return grammar.Production{Head: "S'", Body: []string{"S"}}
}

// prodEpsilon retorna la produccion S -> (epsilon).
func prodEpsilonS() grammar.Production {
	return grammar.Production{Head: "S", Body: []string{}}
}

// --- Tests de SymbolAfterDot, IsComplete y String ---

func TestItem_SymbolAfterDot_DotPos0(t *testing.T) {
	// SPEC-1.1: S -> · S S +  (DotPos=0)
	item := Item{Prod: prodSSPlus(), DotPos: 0}
	got := item.SymbolAfterDot()
	if got != "S" {
		t.Errorf("SymbolAfterDot() = %q, queria %q", got, "S")
	}
}

func TestItem_IsComplete_DotPos0(t *testing.T) {
	// SPEC-1.1: DotPos=0 → no completo
	item := Item{Prod: prodSSPlus(), DotPos: 0}
	if item.IsComplete() {
		t.Error("IsComplete() = true, queria false cuando DotPos=0")
	}
}

func TestItem_String_DotPos0(t *testing.T) {
	// SPEC-1.1: S -> · S S +
	item := Item{Prod: prodSSPlus(), DotPos: 0}
	got := item.String()
	want := "S -> · S S +"
	if got != want {
		t.Errorf("String() = %q, queria %q", got, want)
	}
}

func TestItem_DotPos3_Complete(t *testing.T) {
	// SPEC-1.2: S -> S S + ·  (DotPos=3, completo)
	item := Item{Prod: prodSSPlus(), DotPos: 3}

	if sym := item.SymbolAfterDot(); sym != "" {
		t.Errorf("SymbolAfterDot() = %q, queria \"\"", sym)
	}
	if !item.IsComplete() {
		t.Error("IsComplete() = false, queria true cuando DotPos=len(Body)")
	}
	got := item.String()
	want := "S -> S S + ·"
	if got != want {
		t.Errorf("String() = %q, queria %q", got, want)
	}
}

func TestItem_DotPos1_Middle(t *testing.T) {
	// SPEC-1.3: S -> S · S +
	item := Item{Prod: prodSSPlus(), DotPos: 1}

	if sym := item.SymbolAfterDot(); sym != "S" {
		t.Errorf("SymbolAfterDot() = %q, queria %q", sym, "S")
	}
	if item.IsComplete() {
		t.Error("IsComplete() = true, queria false cuando DotPos=1")
	}
	got := item.String()
	want := "S -> S · S +"
	if got != want {
		t.Errorf("String() = %q, queria %q", got, want)
	}
}

func TestItem_Epsilon_DotPos0(t *testing.T) {
	// SPEC-1.4: S -> ·  (epsilon, DotPos=0)
	item := Item{Prod: prodEpsilonS(), DotPos: 0}

	if sym := item.SymbolAfterDot(); sym != "" {
		t.Errorf("SymbolAfterDot() = %q, queria \"\"", sym)
	}
	if !item.IsComplete() {
		t.Error("IsComplete() = false, queria true para epsilon con DotPos=0")
	}
	got := item.String()
	want := "S -> ·"
	if got != want {
		t.Errorf("String() = %q, queria %q", got, want)
	}
}

func TestItem_SPrime_DotPos0(t *testing.T) {
	// SPEC-1.5: S' -> · S
	item := Item{Prod: prodSPrimeS(), DotPos: 0}

	if sym := item.SymbolAfterDot(); sym != "S" {
		t.Errorf("SymbolAfterDot() = %q, queria %q", sym, "S")
	}
	got := item.String()
	want := "S' -> · S"
	if got != want {
		t.Errorf("String() = %q, queria %q", got, want)
	}
}

// --- Tests de ParseItem ---

func TestParseItem_TableDriven(t *testing.T) {
	// Construir gramatica minima para ParseItem
	g := grammar.New()
	if err := g.AddProduction("S -> S S + | S S * | a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	cases := []struct {
		line    string
		want    Item
		wantErr bool
	}{
		{
			// S' -> . S
			line: "S' -> . S",
			want: Item{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0},
		},
		{
			// S -> S . S +
			line: "S -> S . S +",
			want: Item{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 1},
		},
		{
			// S -> S S + .  (completo)
			line: "S -> S S + .",
			want: Item{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 3},
		},
		{
			// S -> .  (epsilon)
			line: "S -> .",
			want: Item{Prod: grammar.Production{Head: "S", Body: []string{}}, DotPos: 0},
		},
	}

	for _, tc := range cases {
		t.Run(tc.line, func(t *testing.T) {
			got, err := ParseItem(tc.line, g)
			if tc.wantErr {
				if err == nil {
					t.Errorf("esperaba error, no hubo ninguno")
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseItem() error inesperado: %v", err)
			}
			if !got.Equal(tc.want) {
				t.Errorf("ParseItem() = %v, queria %v", got, tc.want)
			}
		})
	}
}

// --- Tests de Equal ---

func TestItem_Equal_SameItem(t *testing.T) {
	a := Item{Prod: prodSSPlus(), DotPos: 1}
	b := Item{Prod: prodSSPlus(), DotPos: 1}
	if !a.Equal(b) {
		t.Error("Equal() = false, queria true para items identicos")
	}
}

func TestItem_Equal_DifferentDotPos(t *testing.T) {
	a := Item{Prod: prodSSPlus(), DotPos: 0}
	b := Item{Prod: prodSSPlus(), DotPos: 1}
	if a.Equal(b) {
		t.Error("Equal() = true, queria false cuando DotPos difiere")
	}
}

func TestItem_Equal_DifferentHead(t *testing.T) {
	a := Item{Prod: prodSSPlus(), DotPos: 0}
	b := Item{Prod: prodSPrimeS(), DotPos: 0}
	if a.Equal(b) {
		t.Error("Equal() = true, queria false cuando Head difiere")
	}
}

func TestItem_Equal_DifferentBody(t *testing.T) {
	a := Item{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "+"}}, DotPos: 0}
	b := Item{Prod: grammar.Production{Head: "S", Body: []string{"S", "S", "*"}}, DotPos: 0}
	if a.Equal(b) {
		t.Error("Equal() = true, queria false cuando Body difiere")
	}
}

// --- Tests de ParseItem: caminos de error ---

// TestParseItem_Error_MissingArrow: linea sin "->" debe retornar error.
func TestParseItem_Error_MissingArrow(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	_, err := ParseItem("S a . b", g)
	if err == nil {
		t.Error("ParseItem sin '->' debia retornar error, pero no lo hizo")
	}
	if !strings.Contains(err.Error(), "formato invalido") {
		t.Errorf("mensaje de error = %q, queria que contuviera %q", err.Error(), "formato invalido")
	}
}

// TestParseItem_Error_EmptyHead: cabeza vacia debe retornar error.
func TestParseItem_Error_EmptyHead(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	_, err := ParseItem("  -> . a", g)
	if err == nil {
		t.Error("ParseItem con cabeza vacia debia retornar error, pero no lo hizo")
	}
	if !strings.Contains(err.Error(), "cabeza") {
		t.Errorf("mensaje de error = %q, queria que contuviera %q", err.Error(), "cabeza")
	}
}

// TestParseItem_Error_MissingDot: cuerpo sin punto "." debe retornar error.
func TestParseItem_Error_MissingDot(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	_, err := ParseItem("S -> a b", g)
	if err == nil {
		t.Error("ParseItem sin '.' debia retornar error, pero no lo hizo")
	}
	if !strings.Contains(err.Error(), "punto") {
		t.Errorf("mensaje de error = %q, queria que contuviera %q", err.Error(), "punto")
	}
}

// --- Tests de containsItem ---

// TestContainsItem_EmptySet: buscar en set vacio siempre retorna false.
func TestContainsItem_EmptySet(t *testing.T) {
	it := Item{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 0}
	if containsItem([]Item{}, it) {
		t.Error("containsItem en set vacio = true, queria false")
	}
}

// TestContainsItem_NotFound: buscar item que no existe en el set retorna false.
func TestContainsItem_NotFound(t *testing.T) {
	set := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 0},
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 1},
	}
	target := Item{Prod: grammar.Production{Head: "S'", Body: []string{"S"}}, DotPos: 0}
	if containsItem(set, target) {
		t.Error("containsItem = true, queria false cuando el item no existe en el set")
	}
}

// TestContainsItem_Found: buscar item que SI existe retorna true.
func TestContainsItem_Found(t *testing.T) {
	target := Item{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 1}
	set := []Item{
		{Prod: grammar.Production{Head: "S", Body: []string{"a"}}, DotPos: 0},
		target,
	}
	if !containsItem(set, target) {
		t.Error("containsItem = false, queria true cuando el item existe en el set")
	}
}

// TestTokenizeWithDot_SPrime: verifica que S' se agrupa como token unico.
func TestTokenizeWithDot_SPrime(t *testing.T) {
	tokens := tokenizeWithDot("S' -> . S")
	// Tokens esperados: ["S'", "->", ".", "S"]
	// Verificar que "S'" es un unico token.
	found := false
	for _, tok := range tokens {
		if tok == "S'" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("tokenizeWithDot no agrupó S' como un token: got %v", tokens)
	}
}
