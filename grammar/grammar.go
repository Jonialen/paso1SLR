// Package grammar define los tipos fundamentales para representar
// una gramatica libre de contexto y parsear su entrada desde texto.
package grammar

import (
	"fmt"
	"strings"
	"unicode"
)

// Production representa una produccion de la forma Head -> Body.
// Body es un slice de strings donde cada elemento es un simbolo.
// Un Body vacio representa la produccion epsilon (A -> e).
type Production struct {
	Head string
	Body []string
}

// String retorna la representacion legible de la produccion.
func (p Production) String() string {
	if len(p.Body) == 0 {
		return fmt.Sprintf("%s -> e", p.Head)
	}
	return fmt.Sprintf("%s -> %s", p.Head, strings.Join(p.Body, " "))
}

// Grammar agrupa todas las producciones y lleva registro de
// cuales simbolos son no-terminales y cuales son terminales.
type Grammar struct {
	Productions  []Production
	NonTerminals map[string]bool
	Terminals    map[string]bool
	StartSymbol  string
}

// New crea una Grammar vacia lista para recibir producciones.
func New() *Grammar {
	return &Grammar{
		NonTerminals: make(map[string]bool),
		Terminals:    make(map[string]bool),
	}
}

// AddProduction agrega una produccion parseada desde texto.
// El formato esperado es: "S -> a S b" o "S -> e" para epsilon.
// Los simbolos se separan por espacios.
func (g *Grammar) AddProduction(line string) error {
	parts := strings.SplitN(line, "->", 2)
	if len(parts) != 2 {
		return fmt.Errorf("formato invalido, se esperaba 'A -> ...': %q", line)
	}

	head := strings.TrimSpace(parts[0])
	if head == "" {
		return fmt.Errorf("la cabeza de la produccion no puede estar vacia")
	}

	// El primer no-terminal agregado se convierte en simbolo inicial.
	g.NonTerminals[head] = true
	if g.StartSymbol == "" {
		g.StartSymbol = head
	}

	// Parsear las alternativas separadas por |.
	alternatives := strings.Split(parts[1], "|")
	for _, alt := range alternatives {
		symbols := tokenize(strings.TrimSpace(alt))

		prod := Production{Head: head}
		if len(symbols) == 1 && symbols[0] == "e" {
			// Produccion epsilon: body vacio.
			prod.Body = []string{}
		} else {
			prod.Body = symbols
		}

		g.Productions = append(g.Productions, prod)
	}

	return nil
}

// Classify recorre todas las producciones y clasifica cada simbolo
// del body como terminal o no-terminal. Debe llamarse despues de
// agregar todas las producciones.
func (g *Grammar) Classify() {
	for _, p := range g.Productions {
		for _, sym := range p.Body {
			if !g.NonTerminals[sym] {
				g.Terminals[sym] = true
			}
		}
	}
}

// ProductionsFor retorna todas las producciones cuya cabeza es head.
func (g *Grammar) ProductionsFor(head string) []Production {
	var result []Production
	for _, p := range g.Productions {
		if p.Head == head {
			result = append(result, p)
		}
	}
	return result
}

// AugmentedStart retorna el simbolo de inicio aumentado (S').
// La gramatica aumentada agrega S' -> S para tener un unico
// punto de aceptacion.
func (g *Grammar) AugmentedStart() string {
	return g.StartSymbol + "'"
}

// Augment agrega la produccion aumentada S' -> S al inicio
// de la lista de producciones.
func (g *Grammar) Augment() {
	augStart := g.AugmentedStart()
	if g.NonTerminals[augStart] {
		return // ya fue aumentada
	}

	augProd := Production{
		Head: augStart,
		Body: []string{g.StartSymbol},
	}

	// Insertar al inicio.
	g.Productions = append([]Production{augProd}, g.Productions...)
	g.NonTerminals[augStart] = true
}

// tokenize separa una cadena de simbolos en tokens individuales.
// Cada caracter que no sea espacio se trata como un simbolo independiente
// EXCEPTO cuando es una letra mayuscula seguida de prima ('), que se
// agrupa como un solo token (ej: S').
func tokenize(s string) []string {
	var tokens []string
	runes := []rune(s)
	i := 0

	for i < len(runes) {
		// Saltar espacios.
		if unicode.IsSpace(runes[i]) {
			i++
			continue
		}

		// Si es letra mayuscula seguida de ', agrupar (ej: S').
		if unicode.IsUpper(runes[i]) && i+1 < len(runes) && runes[i+1] == '\'' {
			tokens = append(tokens, string(runes[i:i+2]))
			i += 2
			continue
		}

		// Cualquier otro caracter es un token individual.
		tokens = append(tokens, string(runes[i]))
		i++
	}

	return tokens
}
