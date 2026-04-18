// Package lr0 — algoritmo de cerradura LR(0).
package lr0

import (
	"fmt"

	"github.com/jonialen/paso1SLR/grammar"
)

// Closure calcula la cerradura LR(0) del conjunto de items inicial.
// Retorna el conjunto resultante y un trace con la razon de cada item.
func Closure(initial []Item, g *grammar.Grammar) ([]Item, []TraceEntry) {
	result := make([]Item, 0)
	trace := make([]TraceEntry, 0)

	// Sembrar los items iniciales.
	for _, item := range initial {
		if !containsItem(result, item) {
			result = append(result, item)
			trace = append(trace, TraceEntry{Item: item, Reason: "ítem inicial"})
		}
	}

	// Expandir hasta que no haya cambios.
	// Se usa indice en lugar de range para poder iterar sobre elementos nuevos.
	i := 0
	for i < len(result) {
		item := result[i]
		sym := item.SymbolAfterDot()

		if sym != "" && g.NonTerminals[sym] {
			// El simbolo tras el punto es un no-terminal: expandir.
			for _, prod := range g.ProductionsFor(sym) {
				newItem := Item{Prod: prod, DotPos: 0}
				if !containsItem(result, newItem) {
					reason := fmt.Sprintf("%s aparece después del punto en %s", sym, item.String())
					result = append(result, newItem)
					trace = append(trace, TraceEntry{Item: newItem, Reason: reason})
				}
			}
		}
		i++
	}

	return result, trace
}
