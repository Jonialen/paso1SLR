// main.go — Calculadora interactiva de CERRADURA LR(0).
// Lee producciones y conjuntos de items desde stdin y muestra
// el resultado de la cerradura con su traza paso a paso.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jonialen/paso1SLR/grammar"
	"github.com/jonialen/paso1SLR/lr0"
)

// ClosureResult contiene el resultado de calcular una cerradura.
type ClosureResult struct {
	Items []lr0.Item
	Trace []lr0.TraceEntry
}

// BuildGrammarFromLines parsea un slice de lineas de produccion,
// clasifica y aumenta la gramatica. Retorna errores de parseo via errOut.
func BuildGrammarFromLines(lines []string, errOut io.Writer) *grammar.Grammar {
	g := grammar.New()
	for _, linea := range lines {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}
		if err := g.AddProduction(linea); err != nil {
			fmt.Fprintf(errOut, "Error en produccion %q: %v\n", linea, err)
		}
	}
	g.Classify()
	g.Augment()
	return g
}

// ComputeClosure parsea un slice de lineas de items y calcula la cerradura.
// Retorna el resultado o un error si ningun item pudo ser parseado.
// Los errores de parseo individuales se escriben en errOut.
func ComputeClosure(itemLines []string, g *grammar.Grammar, errOut io.Writer) (ClosureResult, error) {
	items := make([]lr0.Item, 0, len(itemLines))
	for _, linea := range itemLines {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}
		item, err := lr0.ParseItem(linea, g)
		if err != nil {
			fmt.Fprintf(errOut, "Error al parsear item %q: %v\n", linea, err)
			continue
		}
		items = append(items, item)
	}

	if len(items) == 0 {
		return ClosureResult{}, fmt.Errorf("no se proporcionaron items validos")
	}

	result, trace := lr0.Closure(items, g)
	return ClosureResult{Items: result, Trace: trace}, nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== Calculadora de CERRADURA LR(0) ===")

	// Leer producciones de la gramatica.
	fmt.Println("Ingrese las producciones (línea vacía para terminar):")
	var prodLines []string
	for scanner.Scan() {
		linea := strings.TrimSpace(scanner.Text())
		if linea == "" {
			break
		}
		prodLines = append(prodLines, linea)
	}

	g := BuildGrammarFromLines(prodLines, os.Stderr)

	// Mostrar la gramatica aumentada.
	fmt.Println("\nGramatica aumentada:")
	for _, p := range g.Productions {
		fmt.Printf("  %s\n", p.String())
	}

	// Ciclo: calcular cerraduras hasta que el usuario termine.
	for {
		// Leer items iniciales.
		fmt.Println("\nIngrese ítems iniciales (formato: A -> α . β, línea vacía para terminar):")
		var itemLines []string
		for scanner.Scan() {
			linea := strings.TrimSpace(scanner.Text())
			if linea == "" {
				break
			}
			itemLines = append(itemLines, linea)
		}

		res, err := ComputeClosure(itemLines, g, os.Stderr)
		if err != nil {
			fmt.Println("No se ingresaron items. Saliendo.")
			break
		}

		// Mostrar la traza paso a paso.
		fmt.Println("\nTraza de la cerradura:")
		for i, entry := range res.Trace {
			fmt.Printf("  [%d] %-30s  (%s)\n", i+1, entry.Item.String(), entry.Reason)
		}

		// Mostrar el conjunto final.
		fmt.Printf("\nCERRADURA = { %d items }\n", len(res.Items))
		for _, item := range res.Items {
			fmt.Printf("  %s\n", item.String())
		}

		// Preguntar si calcular otra cerradura.
		fmt.Print("\n¿Calcular otra cerradura? (s/n): ")
		if !scanner.Scan() {
			break
		}
		resp := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if resp != "s" {
			break
		}
	}

}
