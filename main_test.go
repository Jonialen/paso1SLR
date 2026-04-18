// main_test.go — Tests de integracion para la logica extraida de main.go.
// Prueba BuildGrammarFromLines y ComputeClosure sin stdin/stdout.
package main

import (
	"io"
	"strings"
	"testing"

	"github.com/jonialen/paso1SLR/grammar"
)

// discardWriter es un io.Writer que descarta toda la salida (para errores esperados).
type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }

// errCapture es un io.Writer que captura la salida para inspeccionarla.
type errCapture struct {
	sb strings.Builder
}

func (e *errCapture) Write(p []byte) (int, error) {
	return e.sb.Write(p)
}

func (e *errCapture) String() string { return e.sb.String() }

// ============================================================
// Tests de BuildGrammarFromLines
// ============================================================

// TestBuildGrammarFromLines_BasicGrammar: parsear una gramatica simple y verificar
// que se aumenta (tiene produccion S').
func TestBuildGrammarFromLines_BasicGrammar(t *testing.T) {
	lines := []string{
		"S -> a b",
	}
	g := BuildGrammarFromLines(lines, discardWriter{})

	if g == nil {
		t.Fatal("BuildGrammarFromLines retorno nil")
	}

	// Debe existir la produccion aumentada S' -> S.
	hasSPrime := false
	for _, p := range g.Productions {
		if p.Head == "S'" {
			hasSPrime = true
			break
		}
	}
	if !hasSPrime {
		t.Error("gramatica aumentada no tiene produccion S' -> S")
	}
}

// TestBuildGrammarFromLines_MultipleProductions: varias producciones se agregan.
func TestBuildGrammarFromLines_MultipleProductions(t *testing.T) {
	lines := []string{
		"S -> S S + | S S * | a",
	}
	g := BuildGrammarFromLines(lines, discardWriter{})

	// S -> S S + | S S * | a = 3 alternativas + 1 aumentada = 4 producciones.
	if len(g.Productions) < 4 {
		t.Errorf("esperaba al menos 4 producciones (3 + aumentada), got %d", len(g.Productions))
	}
}

// TestBuildGrammarFromLines_EmptyLinesIgnored: lineas vacias no causan error.
func TestBuildGrammarFromLines_EmptyLinesIgnored(t *testing.T) {
	lines := []string{
		"",
		"S -> a",
		"  ",
	}
	g := BuildGrammarFromLines(lines, discardWriter{})
	if g == nil {
		t.Fatal("BuildGrammarFromLines retorno nil con lineas vacias")
	}
}

// TestBuildGrammarFromLines_InvalidProductionReportsError: produccion invalida
// escribe al errOut pero no entra en panico.
func TestBuildGrammarFromLines_InvalidProductionReportsError(t *testing.T) {
	lines := []string{
		"INVALID LINE NO ARROW",
		"S -> a",
	}
	cap := &errCapture{}
	g := BuildGrammarFromLines(lines, cap)

	// Debe haber un mensaje de error en la salida de error.
	if cap.String() == "" {
		t.Error("se esperaba mensaje de error para produccion invalida, pero errOut esta vacio")
	}
	// La gramatica aun debe ser valida (S -> a fue agregada).
	if g == nil {
		t.Fatal("BuildGrammarFromLines retorno nil")
	}
}

// ============================================================
// Tests de ComputeClosure
// ============================================================

// TestComputeClosure_BasicCase: cerradura de [S'→·S] en gramatica S -> a.
func TestComputeClosure_BasicCase(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	itemLines := []string{"S' -> . S"}
	res, err := ComputeClosure(itemLines, g, discardWriter{})
	if err != nil {
		t.Fatalf("ComputeClosure() error inesperado: %v", err)
	}

	// [S'→·S] debe expandir S→a, resultado: 2 items.
	if len(res.Items) != 2 {
		t.Errorf("ComputeClosure len(Items) = %d, queria 2\nItems: %v", len(res.Items), res.Items)
	}
	if len(res.Trace) != len(res.Items) {
		t.Errorf("len(Trace) = %d debe ser igual a len(Items) = %d", len(res.Trace), len(res.Items))
	}
}

// TestComputeClosure_MultipleInitialItems: cerradura con dos items iniciales.
func TestComputeClosure_MultipleInitialItems(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> S S + | S S * | a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	// Dos items iniciales: [S'→·S] y [S→a·] (completo).
	itemLines := []string{
		"S' -> . S",
		"S -> a .",
	}
	res, err := ComputeClosure(itemLines, g, discardWriter{})
	if err != nil {
		t.Fatalf("ComputeClosure() error inesperado: %v", err)
	}

	// 5 items: [S'→·S], [S→a·], [S→·SS+], [S→·SS*], [S→·a]
	if len(res.Items) != 5 {
		t.Errorf("ComputeClosure len(Items) = %d, queria 5\nItems: %v", len(res.Items), res.Items)
	}
}

// TestComputeClosure_NoValidItems: sin items validos debe retornar error.
func TestComputeClosure_NoValidItems(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	// Lineas vacias — ninguna genera un item.
	itemLines := []string{"", "  "}
	_, err := ComputeClosure(itemLines, g, discardWriter{})
	if err == nil {
		t.Error("ComputeClosure con items vacios debia retornar error, pero no lo hizo")
	}
}

// TestComputeClosure_InvalidItemReportsError: item invalido se registra en errOut
// pero items validos siguen siendo procesados.
func TestComputeClosure_InvalidItemReportsError(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	cap := &errCapture{}
	itemLines := []string{
		"INVALID ITEM", // no tiene '->', causara error de parseo.
		"S' -> . S",    // valido.
	}
	res, err := ComputeClosure(itemLines, g, cap)
	if err != nil {
		t.Fatalf("ComputeClosure() no debia fallar si hay al menos un item valido: %v", err)
	}
	if cap.String() == "" {
		t.Error("se esperaba mensaje de error para item invalido, pero errOut esta vacio")
	}
	if len(res.Items) == 0 {
		t.Error("ComputeClosure debia retornar items del item valido")
	}
}

// TestComputeClosure_TraceNotEmpty: el trace no debe estar vacio.
func TestComputeClosure_TraceNotEmpty(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	itemLines := []string{"S' -> . S"}
	res, err := ComputeClosure(itemLines, g, discardWriter{})
	if err != nil {
		t.Fatalf("ComputeClosure() error inesperado: %v", err)
	}
	if len(res.Trace) == 0 {
		t.Error("ComputeClosure retorno trace vacio, se esperaba al menos 1 entrada")
	}
}

// TestComputeClosure_Discards_writer: io.Discard funciona como errOut.
func TestComputeClosure_Discard_errOut(t *testing.T) {
	g := grammar.New()
	if err := g.AddProduction("S -> a"); err != nil {
		t.Fatalf("AddProduction: %v", err)
	}
	g.Classify()
	g.Augment()

	itemLines := []string{"S' -> . S"}
	res, err := ComputeClosure(itemLines, g, io.Discard)
	if err != nil {
		t.Fatalf("ComputeClosure con io.Discard error: %v", err)
	}
	if len(res.Items) == 0 {
		t.Error("ComputeClosure con io.Discard retorno items vacio")
	}
}
