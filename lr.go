package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

type Peticion struct {
	Cadena string `json:"cadena"`
}

type Respuesta struct {
	Mensaje string `json:"mensaje"`
}

type Regla struct {
	LHS string
	Len int
	Str string
}

var reglas = map[int]Regla{
	2: {"E", 3, "E -> E + T"},
	3: {"E", 3, "E -> E - T"},
	4: {"E", 1, "E -> T"},
	5: {"T", 1, "T -> a"},
	6: {"T", 3, "T -> ( E )"},
}

var actionTable = map[int]map[string]string{
	0:  {"a": "d1", "(": "d2", "E": "3", "T": "4"},
	1:  {"+": "r5", "-": "r5", ")": "r5", "#": "r5"},
	2:  {"a": "d1", "(": "d2", "E": "5", "T": "4"},
	3:  {"+": "d6", "-": "d7", "#": "acep"},
	4:  {"+": "r4", "-": "r4", ")": "r4", "#": "r4"},
	5:  {"+": "d6", "-": "d7", ")": "d8"},
	6:  {"a": "d1", "(": "d2", "T": "9"},
	7:  {"a": "d1", "(": "d2", "T": "10"},
	8:  {"+": "r6", "-": "r6", ")": "r6", "#": "r6"},
	9:  {"+": "r2", "-": "r2", ")": "r2", "#": "r2"},
	10: {"+": "r3", "-": "r3", ")": "r3", "#": "r3"},
}

func EscanearLexemas(cadena string) ([]string, []string) {
	re := regexp.MustCompile(`[a-zA-Z_]\w*|\d+|[+\-()]`)
	matches := re.FindAllString(cadena, -1)

	var tokens, lexemas []string
	isAlphaNum := regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

	for _, m := range matches {
		lexemas = append(lexemas, m)
		if isAlphaNum.MatchString(m) {
			tokens = append(tokens, "a")
		} else {
			tokens = append(tokens, m)
		}
	}
	// Corrección de memoria aplicada
	return append(tokens, "#"), append(lexemas, "#")
}

func AnalizarLR(cadena string) string {
	if strings.TrimSpace(cadena) == "" {
		return "<p class='bg-error' style='padding:10px; border-radius:4px;'>Entrada vacía.</p>"
	}

	tokens, lexemas := EscanearLexemas(cadena)
	pilaEstados := []int{0}
	pilaSimbolos := []string{"-"}
	visitedStates := make(map[int]bool)
	visitedStates[0] = true

	htmlSteps := "<h3>Traza de Ejecución (Pasos)</h3><div class='table-container'><table><tr><th>#</th><th>Pila de Estados</th><th>Pila de Símbolos</th><th>Entrada Restante</th><th>Acción Realizada</th></tr>"
	stepCount := 1

	for {
		// Protocolo de seguridad contra desbordamientos
		if len(tokens) == 0 || len(lexemas) == 0 {
			htmlSteps += "<tr><td colspan='5' class='bg-error'>Error crítico: Faltan tokens.</td></tr>"
			break
		}

		estadoActual := pilaEstados[len(pilaEstados)-1]
		simboloActual := tokens[0]
		lexemaActual := lexemas[0]
		accion, ok := actionTable[estadoActual][simboloActual]

		strEstados := strings.Trim(strings.Join(strings.Fields(fmt.Sprint(pilaEstados)), " "), "[]")
		strSimbolos := strings.Join(pilaSimbolos, " ")
		if strSimbolos == "-" {
			strSimbolos = ""
		} else {
			strSimbolos = strings.TrimLeft(strSimbolos, "- ")
		}
		strEntrada := strings.Join(lexemas, " ")

		if !ok {
			htmlSteps += fmt.Sprintf("<tr><td>%d</td><td>%s</td><td>%s</td><td>%s</td><td class='bg-error'>Error Sintáctico cerca de '%s'</td></tr>", stepCount, strEstados, strSimbolos, strEntrada, lexemaActual)
			break
		}

		claseFondo, descAccion := "", ""

		if strings.HasPrefix(accion, "d") {
			claseFondo = "bg-shift"
			nextState, _ := strconv.Atoi(accion[1:])
			descAccion = fmt.Sprintf("Desplazar '%s' (d%d)", lexemaActual, nextState)

			htmlSteps += fmt.Sprintf("<tr class='%s'><td>%d</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>", claseFondo, stepCount, strEstados, strSimbolos, strEntrada, descAccion)

			pilaEstados = append(pilaEstados, nextState)
			pilaSimbolos = append(pilaSimbolos, lexemaActual)
			visitedStates[nextState] = true
			tokens = tokens[1:]
			lexemas = lexemas[1:]

		} else if strings.HasPrefix(accion, "r") {
			claseFondo = "bg-reduce"
			reglaNum, _ := strconv.Atoi(accion[1:])
			regla := reglas[reglaNum]

			pilaEstados = pilaEstados[:len(pilaEstados)-regla.Len]
			pilaSimbolos = pilaSimbolos[:len(pilaSimbolos)-regla.Len]

			estadoTope := pilaEstados[len(pilaEstados)-1]
			gotoStateStr := actionTable[estadoTope][regla.LHS]
			gotoState, _ := strconv.Atoi(gotoStateStr)

			descAccion = fmt.Sprintf("Reducir r%d (%s) → GOTO[%d, %s] = %d", reglaNum, regla.Str, estadoTope, regla.LHS, gotoState)
			htmlSteps += fmt.Sprintf("<tr class='%s'><td>%d</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>", claseFondo, stepCount, strEstados, strSimbolos, strEntrada, descAccion)

			pilaEstados = append(pilaEstados, gotoState)
			pilaSimbolos = append(pilaSimbolos, regla.LHS)
			visitedStates[gotoState] = true

		} else if accion == "acep" {
			claseFondo = "bg-accept"
			htmlSteps += fmt.Sprintf("<tr class='%s'><td>%d</td><td>%s</td><td>%s</td><td>%s</td><td>Aceptar (acep)</td></tr>", claseFondo, stepCount, strEstados, strSimbolos, strEntrada)
			break
		}
		stepCount++
		if stepCount > 100 {
			break
		}
	}
	htmlSteps += "</table></div>"

	actionCols := []string{"a", "+", "-", "(", ")", "#"}
	gotoCols := []string{"E", "T"}

	htmlTable := `
	<h3>Tabla ACTION / GOTO (Referencia)</h3>
	<div class='table-container'>
		<table>
			<tr class='header-group'>
				<th></th>
				<th colspan='6'>ACCIÓN</th>
				<th colspan='2' class='goto-col'>GOTO</th>
			</tr>
			<tr>
				<th>ESTADO</th>`

	for _, col := range actionCols {
		htmlTable += fmt.Sprintf("<th>%s</th>", col)
	}
	for _, col := range gotoCols {
		htmlTable += fmt.Sprintf("<th class='goto-col'>%s</th>", col)
	}
	htmlTable += "</tr>"

	for i := 0; i <= 10; i++ {
		claseOpaca := ""
		if !visitedStates[i] {
			claseOpaca = "opaco"
		}

		htmlTable += fmt.Sprintf("<tr class='%s'><td><b>%d</b></td>", claseOpaca, i)

		for _, col := range actionCols {
			val := actionTable[i][col]
			claseCelda := ""
			if strings.HasPrefix(val, "d") {
				claseCelda = "bg-shift"
			}
			if strings.HasPrefix(val, "r") {
				claseCelda = "bg-reduce"
			}
			if val == "acep" {
				claseCelda = "bg-accept"
			}
			htmlTable += fmt.Sprintf("<td class='%s'>%s</td>", claseCelda, val)
		}

		for _, col := range gotoCols {
			val := actionTable[i][col]
			htmlTable += fmt.Sprintf("<td class='goto-col'><b>%s</b></td>", val)
		}
		htmlTable += "</tr>"
	}
	htmlTable += "</table></div>"

	return htmlTable + htmlSteps
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "index.html") })
	http.HandleFunc("/analizar", func(w http.ResponseWriter, r *http.Request) {
		var pet Peticion
		json.NewDecoder(r.Body).Decode(&pet)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Respuesta{Mensaje: AnalizarLR(pet.Cadena)})
	})

	fmt.Println("Sistemas en línea, señor. Motor LR inicializado y libre de pánicos en el puerto 8080.")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
