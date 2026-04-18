// Package lr0 contiene los algoritmos de construccion de automatas LR(0).
package lr0

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/jonialen/paso1SLR/grammar"
)

// Item representa un ítem LR(0): una produccion con un punto (·)
// que indica el progreso del reconocimiento.
type Item struct {
	Prod   grammar.Production
	DotPos int
}

// TraceEntry registra un paso en la construccion de la cerradura.
type TraceEntry struct {
	Item   Item
	Reason string
}

// SymbolAfterDot retorna el simbolo que sigue al punto.
// Retorna "" si el item es completo.
func (it Item) SymbolAfterDot() string {
	if it.IsComplete() {
		return ""
	}
	return it.Prod.Body[it.DotPos]
}

// IsComplete retorna true cuando el punto ya paso todos los simbolos
// del cuerpo de la produccion.
func (it Item) IsComplete() bool {
	return it.DotPos >= len(it.Prod.Body)
}

// Equal compara dos items elemento por elemento.
func (it Item) Equal(other Item) bool {
	if it.Prod.Head != other.Prod.Head {
		return false
	}
	if len(it.Prod.Body) != len(other.Prod.Body) {
		return false
	}
	for i, sym := range it.Prod.Body {
		if sym != other.Prod.Body[i] {
			return false
		}
	}
	return it.DotPos == other.DotPos
}

// String retorna la representacion legible del item usando · (U+00B7).
// Ejemplos:
//
//	"S' -> · S"        (DotPos=0)
//	"S -> S · S +"     (DotPos=1)
//	"S -> S S + ·"     (completo)
//	"S -> ·"           (epsilon completo)
func (it Item) String() string {
	var sb strings.Builder
	sb.WriteString(it.Prod.Head)
	sb.WriteString(" -> ")

	for i, sym := range it.Prod.Body {
		if i == it.DotPos {
			sb.WriteString("· ")
		}
		sb.WriteString(sym)
		sb.WriteString(" ")
	}

	// Punto al final si esta completo.
	if it.IsComplete() {
		sb.WriteString("·")
	}

	return strings.TrimRight(sb.String(), " ")
}

// containsItem busca un item en un slice usando comparacion element a element.
func containsItem(set []Item, it Item) bool {
	for _, s := range set {
		if s.Equal(it) {
			return true
		}
	}
	return false
}

// ParseItem parsea una linea de texto en formato "A -> α . β" y retorna el Item.
// El punto "." indica la posicion del cursor (DotPos).
// Usa la misma logica de tokenizacion que grammar.tokenize pero incluye ".".
func ParseItem(line string, g *grammar.Grammar) (Item, error) {
	parts := strings.SplitN(line, "->", 2)
	if len(parts) != 2 {
		return Item{}, fmt.Errorf("formato invalido, se esperaba 'A -> ...': %q", line)
	}

	head := strings.TrimSpace(parts[0])
	if head == "" {
		return Item{}, fmt.Errorf("la cabeza del item no puede estar vacia")
	}

	// Tokenizar el cuerpo incluyendo el punto.
	tokens := tokenizeWithDot(strings.TrimSpace(parts[1]))

	// Encontrar la posicion del punto y removerlo.
	dotIdx := -1
	for i, tok := range tokens {
		if tok == "." {
			dotIdx = i
			break
		}
	}
	if dotIdx == -1 {
		return Item{}, fmt.Errorf("no se encontro el punto '.' en: %q", line)
	}

	// Construir el body sin el punto.
	body := make([]string, 0, len(tokens)-1)
	for i, tok := range tokens {
		if i != dotIdx {
			body = append(body, tok)
		}
	}

	// Un body con solo "e" (epsilon) queda vacio.
	if len(body) == 1 && body[0] == "e" {
		body = []string{}
	}

	dotPos := dotIdx
	prod := grammar.Production{Head: head, Body: body}
	return Item{Prod: prod, DotPos: dotPos}, nil
}

// tokenizeWithDot es como grammar.tokenize pero incluye "." como token valido.
// Cada caracter que no sea espacio es su propio token, EXCEPTO letra mayuscula
// seguida de prima (') que se agrupa como S'.
func tokenizeWithDot(s string) []string {
	var tokens []string
	runes := []rune(s)
	i := 0

	for i < len(runes) {
		if unicode.IsSpace(runes[i]) {
			i++
			continue
		}

		// Letra mayuscula seguida de ' → agrupar como S'.
		if unicode.IsUpper(runes[i]) && i+1 < len(runes) && runes[i+1] == '\'' {
			tokens = append(tokens, string(runes[i:i+2]))
			i += 2
			continue
		}

		// Cualquier otro caracter es token individual (incluye '.').
		tokens = append(tokens, string(runes[i]))
		i++
	}

	return tokens
}
