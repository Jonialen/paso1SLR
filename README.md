# Calculadora de CERRADURA LR(0)

Implementacion de la funcion **CERRADURA** (Closure) para items LR(0), correspondiente al **Problema 2** de la Actividad Practica: Primer paso para gramatica SLR.

**Curso:** Diseno de Lenguajes de Programacion — UVG, 2026

## Estructura del proyecto

```
paso1SLR/
├── grammar/            # Paquete: representacion de gramaticas libres de contexto
│   └── grammar.go      # Tipos Production, Grammar; parser de producciones
├── lr0/                # Paquete: logica LR(0)
│   ├── item.go         # Tipo Item (item con punto), ParseItem, TraceEntry
│   ├── item_test.go    # Tests unitarios del tipo Item y ParseItem
│   ├── closure.go      # Funcion Closure (cerradura LR(0))
│   └── closure_test.go # Tests unitarios de Closure con las 3 gramaticas
├── main.go             # CLI interactivo
├── main_test.go        # Tests de integracion del CLI
├── go.mod
└── docs/               # Enunciado de la actividad
```

## Requisitos

- **Go 1.22+** (probado con Go 1.26.2)
- Sin dependencias externas

## Como ejecutar

```bash
# Compilar y ejecutar
go run main.go

# O compilar el binario
go build -o cerradura
./cerradura
```

## Como usar

El programa es interactivo. Sigue estos pasos:

### 1. Ingresar las producciones de la gramatica

Cada produccion se escribe en formato `A -> cuerpo`. Se pueden usar alternativas con `|`.  
Para epsilon se usa `e`. Linea vacia para terminar.

```
=== Calculadora de CERRADURA LR(0) ===
Ingrese las producciones (linea vacia para terminar):
> S -> S S + | S S * | a
>
```

### 2. La gramatica se aumenta automaticamente

El programa agrega la produccion `S' -> S` y muestra la gramatica completa:

```
Gramatica aumentada:
  S' -> S
  S -> S S +
  S -> S S *
  S -> a
```

### 3. Ingresar los items iniciales

El formato es `A -> alfa . beta` donde `.` marca la posicion del punto.  
Linea vacia para terminar.

```
Ingrese items iniciales (formato: A -> alfa . beta, linea vacia para terminar):
> S' -> . S
>
```

### 4. Ver el resultado

El programa muestra la traza paso a paso y el conjunto final:

```
Traza de la cerradura:
  [1] S' -> · S                      (item inicial)
  [2] S -> · S S +                   (S aparece despues del punto en S' -> · S)
  [3] S -> · S S *                   (S aparece despues del punto en S' -> · S)
  [4] S -> · a                       (S aparece despues del punto en S' -> · S)

CERRADURA = { 4 items }
  S' -> · S
  S -> · S S +
  S -> · S S *
  S -> · a
```

### 5. Calcular otra cerradura (opcional)

El programa pregunta si deseas calcular otra cerradura con la misma gramatica. Esto permite probar distintos items iniciales sin reingresar las producciones.

## Ejemplos con las 3 gramaticas

### Gramatica 1: `S -> SS+ | SS* | a`

| Item inicial | Cerradura |
|---|---|
| `S' -> . S` | `{S'->·S, S->·SS+, S->·SS*, S->·a}` (4 items) |
| `S -> S . S +` | `{S->S·S+, S->·SS+, S->·SS*, S->·a}` (4 items) |
| `S -> S S . +` | `{S->SS·+}` (1 item, + es terminal) |
| `S -> a .` | `{S->a·}` (1 item, completo) |

### Gramatica 2: `S -> (S) | e`

| Item inicial | Cerradura |
|---|---|
| `S' -> . S` | `{S'->·S, S->·(S), S->·}` (3 items, incluye epsilon) |
| `S -> ( . S )` | `{S->(·S), S->·(S), S->·}` (3 items) |

### Gramatica 3: `S -> L`, `L -> aL | a`

| Item inicial | Cerradura |
|---|---|
| `S' -> . S` | `{S'->·S, S->·L, L->·aL, L->·a}` (4 items) |
| `S -> . L` | `{S->·L, L->·aL, L->·a}` (3 items) |
| `L -> . a L` | `{L->·aL}` (1 item, a es terminal) |

## Como correr los tests

```bash
# Todos los tests
go test ./...
```

## El algoritmo CERRADURA

```
CERRADURA(I):
  J = I
  repetir
    para cada item [A -> alfa . B beta] en J:
      si B es un no-terminal:
        para cada produccion B -> gamma:
          si [B -> . gamma] no esta en J:
            agregar [B -> . gamma] a J
  hasta que no se agreguen mas items
  retornar J
```

La implementacion usa un **indice que avanza** mientras el slice crece (worklist pattern), lo que garantiza que cada item nuevo se procesa exactamente una vez.

