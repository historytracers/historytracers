// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// This file reads the mathematical structures that a symbol-by-symbol
// replacement cannot describe: derivatives, limits, sums with their bounds,
// roots, subscripts, factorials, and presentation MathML. It only describes the
// expressions: nothing is evaluated.

type htMathTemplates map[string]htAudioTerm

var htMathStructureTerms = htMathTemplates{
	"derivative":               {"derivative of {f} with respect to {v}", "derivada de {f} respecto a {v}", "derivada de {f} em relação a {v}"},
	"partial_derivative":       {"partial derivative of {f} with respect to {v}", "derivada parcial de {f} respecto a {v}", "derivada parcial de {f} em relação a {v}"},
	"ordered_derivative":       {"derivative of order {n} of {f} with respect to {v}", "derivada de orden {n} de {f} respecto a {v}", "derivada de ordem {n} de {f} em relação a {v}"},
	"ordered_partial":          {"partial derivative of order {n} of {f} with respect to {v}", "derivada parcial de orden {n} de {f} respecto a {v}", "derivada parcial de ordem {n} de {f} em relação a {v}"},
	"derivative_operator":      {"derivative with respect to {v}", "derivada respecto a {v}", "derivada em relação a {v}"},
	"partial_operator":         {"partial derivative with respect to {v}", "derivada parcial respecto a {v}", "derivada parcial em relação a {v}"},
	"ordered_operator":         {"derivative of order {n} with respect to {v}", "derivada de orden {n} respecto a {v}", "derivada de ordem {n} em relação a {v}"},
	"ordered_partial_operator": {"partial derivative of order {n} with respect to {v}", "derivada parcial de orden {n} respecto a {v}", "derivada parcial de ordem {n} em relação a {v}"},
	"prime":                    {"derivative of {f}", "derivada de {f}", "derivada de {f}"},
	"ordered_prime":            {"derivative of order {n} of {f}", "derivada de orden {n} de {f}", "derivada de ordem {n} de {f}"},
	"time_derivative":          {"time derivative of {f}", "derivada temporal de {f}", "derivada temporal de {f}"},
	"second_time_derivative":   {"second time derivative of {f}", "segunda derivada temporal de {f}", "segunda derivada temporal de {f}"},
	"bounded":                  {"{o} from {l} to {u} of", "{o} desde {l} hasta {u} de", "{o} de {l} até {u} de"},
	"lower_bound":              {"{o} from {l} of", "{o} desde {l} de", "{o} de {l} de"},
	"over_set":                 {"{o} over {l} of", "{o} sobre {l} de", "{o} sobre {l} de"},
	"upper_bound":              {"{o} up to {u} of", "{o} hasta {u} de", "{o} até {u} de"},
	"limit":                    {"limit as {l} of", "límite cuando {l} de", "limite quando {l} de"},
	"tends_to":                 {"tends to", "tiende a", "tende a"},
	"root":                     {"root of order {n} of {f}", "raíz de orden {n} de {f}", "raiz de ordem {n} de {f}"},
	"subscript":                {"subscript", "subíndice", "índice"},
	"overscript":               {"overscript", "superíndice superior", "sobrescrito superior"},
	"factorial":                {"factorial", "factorial", "fatorial"},
	"double_factorial":         {"double factorial", "doble factorial", "fatorial duplo"},
	"absolute":                 {"absolute value of", "valor absoluto de", "valor absoluto de"},
	"norm":                     {"norm of", "norma de", "norma de"},
	"floor":                    {"floor of", "parte entera inferior de", "piso de"},
	"ceiling":                  {"ceiling of", "parte entera superior de", "teto de"},
	"gradient":                 {"gradient of", "gradiente de", "gradiente de"},
	"divergence":               {"divergence of", "divergencia de", "divergência de"},
	"curl":                     {"curl of", "rotacional de", "rotacional de"},
	"laplacian":                {"Laplacian of", "laplaciano de", "laplaciano de"},
	"vector":                   {"vector", "vector", "vetor"},
	"bar":                      {"bar over", "barra sobre", "barra sobre"},
	"matrix":                   {"matrix", "matriz", "matriz"},
	"row":                      {"row", "fila", "linha"},
	"column":                   {"column", "columna", "coluna"},
	"end_matrix":               {"end matrix", "fin de la matriz", "fim da matriz"},
	"and":                      {"and", "y", "e"},
}

func htMathTerm(key string, lang string, values ...string) string {
	return strings.NewReplacer(values...).Replace(htMathStructureTerms[key].text(lang))
}

const (
	htMathLetter   = `[A-Za-zα-ωΑ-Ωϕϵ]`
	htMathOrder    = `(?:\^\(?\d+\)?|[²³⁴⁵⁶⁷⁸⁹])?`
	htMathFunction = htMathLetter + `(?:\([^()\n]*\))?`
	htMathBound    = `(?:\{[^{}\n]+\}|\([^()\n]+\)|[+−-]?\d+(?:\.\d+)?|[+−-]?∞|[+−-]?[\p{L}\d]+)`
	htLargeSymbols = "∫∬∭∮∯∰∑∏∐⋂⋃"
)

var (
	htDerivativeRegex      = regexp.MustCompile(`[d∂ⅆ]` + htMathOrder + `\s*(?:` + htMathFunction + `)?\s*/\s*(?:[d∂ⅆ]` + htMathLetter + htMathOrder + `\s*)+`)
	htDerivativePartsRegex = regexp.MustCompile(`^([d∂])(?:\^(\d+))?(` + htMathFunction + `)?/((?:[d∂]` + htMathLetter + `(?:\^\d+)?)+)$`)
	htDerivativeVarRegex   = regexp.MustCompile(`([d∂])(` + htMathLetter + `)(?:\^(\d+))?`)
	htGroupedOrderRegex    = regexp.MustCompile(`\^\((\d+)\)`)
	htSuperscriptRun       = regexp.MustCompile(`[⁰¹²³⁴⁵⁶⁷⁸⁹⁺⁻ⁿ]+`)
	htSubscriptRun         = regexp.MustCompile(`[₀₁₂₃₄₅₆₇₈₉₊₋]+`)

	htBoundsRegex       = regexp.MustCompile(`([` + htLargeSymbols + `]|\blim)\s*(?:_\s*(` + htMathBound + `))\s*(?:\^\s*(` + htMathBound + `))?\s*`)
	htScriptBoundsRegex = regexp.MustCompile(`([` + htLargeSymbols + `])([₀₁₂₃₄₅₆₇₈₉₊₋]+)([⁰¹²³⁴⁵⁶⁷⁸⁹⁺⁻ⁿ]+)?\s*`)
	htVariableSubRegex  = regexp.MustCompile(`(` + htMathLetter + `)_(\{[^{}\n]+\}|\([^()\n]+\)|[\p{L}\d]+)`)
	htPrimeRegex        = regexp.MustCompile(`([a-z])(″|‴|′{1,3}|'{1,3})(\(?)`)
	htFactorialRegex    = regexp.MustCompile(`(\d+|` + htMathLetter + `|\([^()\n]+\))(!{1,2})`)

	htFloorRegex      = regexp.MustCompile(`⌊([^⌊⌋\n]+)⌋`)
	htCeilingRegex    = regexp.MustCompile(`⌈([^⌈⌉\n]+)⌉`)
	htNormRegex       = regexp.MustCompile(`‖([^‖\n]+)‖`)
	htLaplacianRegex  = regexp.MustCompile(`∇\s*(?:²|\^\(?2\)?)\s*`)
	htDivergenceRegex = regexp.MustCompile(`∇\s*[·⋅]\s*`)
	htCurlRegex       = regexp.MustCompile(`∇\s*×\s*`)
	htGradientRegex   = regexp.MustCompile(`∇\s*(` + htMathLetter + `)`)
	htPowerMinusRegex = regexp.MustCompile(`([⁰¹²³⁴⁵⁶⁷⁸⁹])\s+-\s+`)
	htAsteriskRegex   = regexp.MustCompile(`(\d) ?\* ?(\d)`)
	htFractionRegex   = regexp.MustCompile(`(\d+)\s*/\s*(\d+)`)

	htGreekScriptRegex = regexp.MustCompile(`[ \t]*\(\s*([\p{Greek}\p{Mn}]{2,}(?:\s+[\p{Greek}\p{Mn}]+)*)\s*\)`)
	htNumberSetRegex   = regexp.MustCompile(`[ \t]*(\(?)[ \t]*([ℕℤℚℝℂℙ])[₀⁺*]?(?:[ \t]*(\)))?`)
)

// htDescribeDerivative reads Leibniz notation ("d²y/dx²", "∂f/∂x"). It returns
// false when the orders do not match or the text is not a derivative.
func htDescribeDerivative(text string, lang string) (string, bool) {
	compact := strings.Join(strings.Fields(strings.ReplaceAll(text, "ⅆ", "d")), "")
	compact = htSuperscriptRun.ReplaceAllStringFunc(compact, func(run string) string {
		return "^" + htScriptDigits.Replace(run)
	})
	compact = htGroupedOrderRegex.ReplaceAllString(compact, "^$1")
	parts := htDerivativePartsRegex.FindStringSubmatch(compact)
	if parts == nil {
		return "", false
	}

	power := func(digits string) int {
		if digits == "" {
			return 1
		}
		value, _ := strconv.Atoi(digits)
		return value
	}
	order := power(parts[2])
	total := 0
	var variables []string
	for _, variable := range htDerivativeVarRegex.FindAllStringSubmatch(parts[4], -1) {
		// "do/da" and "de/di" are Portuguese and Spanish words.
		if variable[1] != parts[1] || (variable[1] == "d" && strings.Contains("aeioAEIO", variable[2])) {
			return "", false
		}
		total += power(variable[3])
		variables = append(variables, variable[2])
	}
	if order < 1 || total != order {
		return "", false
	}

	partial := parts[1] == "∂"
	key := "derivative"
	switch {
	case parts[3] == "" && order == 1 && partial:
		key = "partial_operator"
	case parts[3] == "" && order == 1:
		key = "derivative_operator"
	case parts[3] == "" && partial:
		key = "ordered_partial_operator"
	case parts[3] == "":
		key = "ordered_operator"
	case order == 1 && partial:
		key = "partial_derivative"
	case order > 1 && partial:
		key = "ordered_partial"
	case order > 1:
		key = "ordered_derivative"
	}
	return htMathTerm(key, lang, "{f}", parts[3], "{n}", strconv.Itoa(order),
		"{v}", strings.Join(variables, " "+htMathTerm("and", lang)+" ")), true
}

// htDescribeBounds reads a large operator, or "lim", with its limits.
func htDescribeBounds(operator string, lower string, upper string, lang string) string {
	trim := func(bound string) string { return strings.Trim(bound, "{}() ") }
	lower, upper = trim(lower), trim(upper)
	if operator == "lim" {
		return htMathTerm("limit", lang, "{l}", strings.ReplaceAll(lower, "→", " "+htMathTerm("tends_to", lang)+" "))
	}

	key := "bounded"
	if upper == "" {
		key = "lower_bound"
		if !strings.Contains(lower, "=") {
			// A set or a region, not the start of a count.
			key = "over_set"
		}
	} else if lower == "" {
		key = "upper_bound"
	}
	symbol, _ := utf8.DecodeRuneInString(operator)
	return htMathTerm(key, lang, "{o}", htMathSymbolTerms[symbol].text(lang), "{l}", lower, "{u}", upper)
}

func htPrimeOrder(mark string) int {
	switch mark {
	case "″":
		return 2
	case "‴":
		return 3
	}
	return utf8.RuneCountInString(mark)
}

func htDescribePrime(function string, order int, lang string) string {
	if order == 1 {
		return htMathTerm("prime", lang, "{f}", function)
	}
	return htMathTerm("ordered_prime", lang, "{f}", function, "{n}", strconv.Itoa(order))
}

// htConvertMathNotation reads the structures of a plain-text line. Ordinary
// operators are converted later by htReplaceMath.
func htConvertMathNotation(line string, lang string) string {
	around := func(text string, before string, after string) string {
		if htEndsWithWord(before) {
			text = " " + text
		}
		return text + htSpaceBefore(after)
	}

	if strings.Contains(line, "/") && strings.ContainsAny(line, "d∂ⅆ") {
		line = htReplaceWithContext(line, htDerivativeRegex, func(groups []string, before string, after string) (string, bool) {
			core := strings.TrimRight(groups[0], " \t")
			description, ok := htDescribeDerivative(core, lang)
			if space := strings.LastIndexAny(core, " \t"); !ok && space > 0 {
				// "∫ dy/dx dx": the last differential belongs to the integral.
				core = strings.TrimRight(core[:space], " \t")
				description, ok = htDescribeDerivative(core, lang)
			}
			if !ok || htEndsWithWord(before) || (core == groups[0] && htStartsWithWord(after)) {
				return "", false
			}
			return description + groups[0][len(core):], true
		})
	}
	line = htConvertIntegrals(line, lang)
	if strings.ContainsAny(line, htLargeSymbols) {
		line = htScriptBoundsRegex.ReplaceAllStringFunc(line, func(match string) string {
			parts := htScriptBoundsRegex.FindStringSubmatch(match)
			return htDescribeBounds(parts[1], htScriptDigits.Replace(parts[2]), htScriptDigits.Replace(parts[3]), lang) + " "
		})
	}
	if strings.Contains(line, "_") {
		line = htReplaceWithContext(line, htBoundsRegex, func(groups []string, _ string, _ string) (string, bool) {
			return htDescribeBounds(groups[1], groups[2], groups[3], lang) + " ", true
		})
	}
	if strings.ContainsAny(line, "∇⌊⌈‖") {
		line = htLaplacianRegex.ReplaceAllString(line, htMathTerm("laplacian", lang)+" ")
		line = htDivergenceRegex.ReplaceAllString(line, htMathTerm("divergence", lang)+" ")
		line = htCurlRegex.ReplaceAllString(line, htMathTerm("curl", lang)+" ")
		line = htGradientRegex.ReplaceAllString(line, htMathTerm("gradient", lang)+" $1")
		line = htFloorRegex.ReplaceAllString(line, htMathTerm("floor", lang)+" ($1)")
		line = htCeilingRegex.ReplaceAllString(line, htMathTerm("ceiling", lang)+" ($1)")
		line = htNormRegex.ReplaceAllString(line, htMathTerm("norm", lang)+" ($1)")
	}
	if strings.ContainsAny(line, "'′″‴") {
		line = htReplaceWithContext(line, htPrimeRegex, func(groups []string, before string, _ string) (string, bool) {
			// An apostrophe is a derivative only in "f'(x)"; A′ is a point.
			isCall := groups[3] == "("
			if htEndsWithWord(before) || !isCall && (strings.Contains(groups[2], "'") || !strings.Contains("fghuvy", groups[1])) {
				return "", false
			}
			description := htDescribePrime(groups[1], htPrimeOrder(groups[2]), lang)
			return description + groups[3], true
		})
	}
	if strings.Contains(line, "!") {
		line = htReplaceWithContext(line, htFactorialRegex, func(groups []string, before string, after string) (string, bool) {
			// Texts celebrate results ("they add up to 9!"), so a number needs an
			// operator after the mark to be a factorial.
			rest := strings.TrimLeft(after, " ")
			next, size := utf8.DecodeRuneInString(rest)
			hasOperator := size > 0 && strings.ContainsRune("=+−×÷/·≈<>≤≥^)", next) && !strings.HasPrefix(after, "=")
			isVariable := len(groups[1]) == 1 && strings.Contains("nkmr", groups[1])
			if htEndsWithWord(before) || strings.HasPrefix(after, "!") || !(hasOperator || isVariable) {
				return "", false
			}
			if groups[1][0] == '(' && !hasOperator {
				return "", false
			}
			key := "factorial"
			if groups[2] == "!!" {
				key = "double_factorial"
			}
			return groups[1] + " " + htMathTerm(key, lang) + htSpaceBefore(after), true
		})
	}
	if strings.Contains(line, "_") {
		line = htReplaceWithContext(line, htVariableSubRegex, func(groups []string, before string, after string) (string, bool) {
			if htEndsWithWord(before) || strings.HasPrefix(after, "_") {
				return "", false
			}
			return groups[1] + " " + htMathTerm("subscript", lang) + " " + strings.Trim(groups[2], "{}()") + htSpaceBefore(after), true
		})
	}
	if strings.ContainsAny(line, "⁰¹²³⁴⁵⁶⁷⁸⁹⁺⁻ⁿ₀₁₂₃₄₅₆₇₈₉₊₋") {
		// "c² - b²": nothing else uses a hyphen after a power.
		line = htPowerMinusRegex.ReplaceAllString(line, "$1 − ")
		line = htReplaceWithContext(line, htSubscriptRun, func(groups []string, before string, after string) (string, bool) {
			return around(htMathTerm("subscript", lang)+" "+htScriptDigits.Replace(groups[0]), before, after), true
		})
		line = htReplaceWithContext(line, htSuperscriptRun, func(groups []string, before string, after string) (string, bool) {
			run := groups[0]
			if run == "⁺" || run == "⁻" {
				return around(htScriptDigits.Replace(run), before, after), true
			}
			// One digit already has its own words ("squared"), except ⁿ.
			if utf8.RuneCountInString(run) == 1 && run != "ⁿ" {
				return "", false
			}
			exponent := strings.NewReplacer("−", htDomainTerm("minus", lang)+" ", "+", htDomainTerm("plus", lang)+" ").Replace(htScriptDigits.Replace(run))
			return around(htMathSymbolTerms['^'].text(lang)+" "+exponent, before, after), true
		})
	}
	if strings.Contains(line, "*") {
		line = htAsteriskRegex.ReplaceAllString(line, "$1 × $2")
	}
	if strings.Contains(line, "/") && strings.ContainsAny(line, "=+×÷√∑∫≈") {
		// Without an operator next to it, "1/2" can be the first part of two.
		line = htReplaceWithContext(line, htFractionRegex, func(groups []string, before string, after string) (string, bool) {
			if htEndsInsideNumber(before) || htStartsWithWord(after) || strings.HasSuffix(before, "/") || strings.HasPrefix(after, "/") {
				return "", false
			}
			previous, _ := utf8.DecodeLastRuneInString(strings.TrimRight(before, " ("))
			next, _ := utf8.DecodeRuneInString(strings.TrimLeft(after, " )"))
			if !strings.ContainsRune(htOperators+"·−", previous) && !strings.ContainsRune(htOperators+"·−", next) {
				return "", false
			}
			return groups[1] + " ÷ " + groups[2], true
		})
	}
	return line
}

// Names of the capital Greek letters are composed from the small ones.
func htCapitalGreekName(name string, lang string) string {
	switch lang {
	case "es-ES":
		return name + " mayúscula"
	case "pt-BR":
		return name + " maiúsculo"
	}
	return "capital " + name
}

// htConvertGreekLetters names the Greek letters used as symbols. Greek words
// are not spelled: the voices cannot read them, so a Greek word between
// parentheses, always next to its transliteration, is removed.
func htConvertGreekLetters(text string, lang string) string {
	text = htGreekScriptRegex.ReplaceAllString(text, "")

	runes := []rune(text)
	var builder strings.Builder
	builder.Grow(len(text))
	isGreek := func(index int) bool {
		return index >= 0 && index < len(runes) && unicode.Is(unicode.Greek, runes[index]) && unicode.IsLetter(runes[index])
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r < 0x0370 || !isGreek(i) || isGreek(i-1) || isGreek(i+1) {
			builder.WriteRune(r)
			continue
		}

		small := string(unicode.ToLower(r))
		name := htConvertGreekLetter(small, lang)
		if name == small {
			builder.WriteRune(r)
			continue
		}
		if unicode.IsUpper(r) {
			if i > 0 && i+1 < len(runes) && runes[i-1] == '(' && runes[i+1] == ')' {
				written := strings.TrimRight(strings.TrimSuffix(builder.String(), "("), " ")
				if strings.HasSuffix(strings.ToLower(written), name) {
					// "sigma (Σ)": the name was already read.
					builder.Reset()
					builder.WriteString(written)
					i++
					continue
				}
			}
			name = htCapitalGreekName(name, lang)
		}
		if i > 0 && htIsWordRune(runes[i-1]) {
			builder.WriteByte(' ')
		}
		builder.WriteString(name)
		if i+1 < len(runes) && htIsWordRune(runes[i+1]) && !strings.ContainsRune("⁰¹²³⁴⁵⁶⁷⁸⁹", runes[i+1]) {
			builder.WriteByte(' ')
		}
	}
	return builder.String()
}

var htNumberSets = map[string]htAudioTerm{
	"ℕ": {"natural numbers", "números naturales", "números naturais"},
	"ℤ": {"integers", "números enteros", "números inteiros"},
	"ℚ": {"rational numbers", "números racionales", "números racionais"},
	"ℝ": {"real numbers", "números reales", "números reais"},
	"ℂ": {"complex numbers", "números complejos", "números complexos"},
	"ℙ": {"prime numbers", "números primos", "números primos"},
}

// htConvertNumberSets names the sets used in expressions ("x ∈ ℝ") and removes
// the symbols that only illustrate the text, as in "natural numbers (ℕ)".
func htConvertNumberSets(text string, lang string) string {
	if !strings.ContainsAny(text, "ℕℤℚℝℂℙ") {
		return text
	}
	return htReplaceWithContext(text, htNumberSetRegex, func(groups []string, before string, after string) (string, bool) {
		opening, closing := groups[1], groups[3]
		trimmed := strings.TrimRight(before, " ")
		previous, _ := utf8.DecodeLastRuneInString(trimmed)
		isOperand := trimmed != "" && (unicode.Is(unicode.Sm, previous) || strings.ContainsRune("→:", previous))
		if previous == '_' || previous == '{' {
			// The region of an integral is read with it.
			return "", false
		}
		if !isOperand {
			if opening != "" && closing != "" {
				return "", true
			}
			return opening + closing, true
		}
		return " " + opening + htNumberSets[groups[2]].text(lang) + closing + htSpaceBefore(after), true
	})
}

// htPowerWords reads an exponent of any size.
func htPowerWords(exponent string, lang string) string {
	if len(exponent) == 1 && exponent[0] >= '0' && exponent[0] <= '9' {
		return htSuperscriptToWord(exponent, lang)
	}
	return " " + htMathSymbolTerms['^'].text(lang) + " " + htGroupMath(exponent)
}

// htGroupMath adds parentheses to a part of an expression with several terms.
func htGroupMath(text string) string {
	if !strings.ContainsAny(text, " +−-×÷=") || htIsFullyParenthesized(text) {
		return text
	}
	if number := strings.TrimLeft(text, "−-"); number != text && !strings.ContainsAny(number, " +−-×÷=") {
		return text
	}
	return "(" + text + ")"
}

func htElementChildren(node *html.Node) []*html.Node {
	var children []*html.Node
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode {
			children = append(children, child)
		}
	}
	return children
}

func htNodeAttribute(node *html.Node, key string) (string, bool) {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val, true
		}
	}
	return "", false
}

// htLinearMath joins the raw tokens of a MathML node, to recognize derivatives
// and accents before their words are localized.
func htLinearMath(node *html.Node) string {
	if node.Type == html.TextNode {
		return strings.TrimSpace(node.Data)
	}
	if children := htElementChildren(node); node.Data == "msup" && len(children) == 2 {
		return htLinearMath(children[0]) + "^" + htLinearMath(children[1])
	}
	var builder strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		builder.WriteString(htLinearMath(child))
	}
	return builder.String()
}

func htIsIntegralExpression(node *html.Node) bool {
	for node.Parent != nil && node.Data != "math" {
		node = node.Parent
	}
	return strings.ContainsAny(htLinearMath(node), htIntegralSymbols)
}

func htNextElement(node *html.Node) *html.Node {
	for next := node.NextSibling; next != nil; next = next.NextSibling {
		if next.Type == html.ElementNode {
			return next
		}
	}
	return nil
}

func htPreviousElement(node *html.Node) *html.Node {
	for previous := node.PrevSibling; previous != nil; previous = previous.PrevSibling {
		if previous.Type == html.ElementNode {
			return previous
		}
	}
	return nil
}

// htMathTokenToText reads the operators and identifiers that depend on their
// position in the expression.
func htMathTokenToText(node *html.Node, lang string) string {
	token := strings.TrimSpace(htLinearMath(node))
	switch token {
	case "\u2061", "\u2063", "\u2064":
		// Invisible operators that are not read.
		return ""
	case "\u2062":
		return "×"
	}

	if node.Data == "mo" {
		switch token {
		case "!", "!!":
			if form, _ := htNodeAttribute(node, "form"); token == "!" && (form == "prefix" || htPreviousElement(node) == nil) {
				return htMathSymbolTerms['¬'].text(lang)
			}
			if token == "!!" {
				return htMathTerm("double_factorial", lang)
			}
			return htMathTerm("factorial", lang)
		case "/":
			return "÷"
		case "*", "·", "⋅":
			if token != "*" && htIsIntegralExpression(node) {
				// "F · dr" is a scalar product.
				return "·"
			}
			return "×"
		}
	}

	// Inside an expression a hyphen is always a minus sign.
	return strings.ReplaceAll(token, "-", "−")
}

// htMathChildrenToText joins the parts of an expression.
func htMathChildrenToText(node *html.Node, lang string) string {
	var parts []string
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		part := htMathNodeToText(child, lang)
		if part == "" {
			continue
		}
		if child.Type == html.ElementNode && child.Data == "mfrac" {
			previous, next := htPreviousElement(child), htNextElement(child)
			previousIsFraction := previous != nil && previous.Data == "mfrac"
			if previousIsFraction || (next != nil && next.Data == "mfrac") {
				part = "(" + part + ")"
			}
			if previousIsFraction {
				// Adjacent fractions in MathML represent implicit multiplication.
				parts = append(parts, "×")
			}
		}
		parts = append(parts, part)
	}
	return strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
}

// htMathNodeToText reads a presentation MathML node.
func htMathNodeToText(node *html.Node, lang string) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return strings.TrimSpace(node.Data)
	}
	if node.Type != html.ElementNode || htIsNonReadableElement(node) {
		return ""
	}
	if node.Data == "math" {
		// The description written by the author is better than any reading.
		for _, key := range []string{"aria-label", "alttext"} {
			if label, ok := htNodeAttribute(node, key); ok && strings.TrimSpace(label) != "" {
				return strings.TrimSpace(label)
			}
		}
		if htIsIntegralExpression(node) {
			return htJoinDifferentials(htMathChildrenToText(node, lang))
		}
	}

	children := htElementChildren(node)
	part := func(index int) string { return htMathNodeToText(children[index], lang) }

	switch node.Data {
	case "annotation", "annotation-xml", "mphantom", "none", "mspace":
		return ""
	case "mi", "mn", "mo":
		if len(children) == 0 {
			return htMathTokenToText(node, lang)
		}
	case "mfrac":
		if len(children) < 2 {
			return ""
		}
		if description, ok := htDescribeDerivative(htLinearMath(children[0])+"/"+htLinearMath(children[1]), lang); ok {
			return description
		}
		numerator, denominator := part(0), part(1)
		if numerator == "" || denominator == "" {
			return ""
		}
		if parts := htFractionDifferential.FindStringSubmatch(numerator); parts != nil && htIsIntegralExpression(node) {
			// The differential of an integral can be in the numerator.
			numerator = strings.TrimSpace(parts[1])
			if numerator == "" {
				numerator = "1"
			}
			return htRenderMathFraction(numerator, denominator, lang) + " d" + parts[2]
		}
		return htRenderMathFraction(numerator, denominator, lang)
	case "msqrt":
		return htMathSymbolTerms['√'].text(lang) + " " + htGroupMath(htMathChildrenToText(node, lang))
	case "mroot":
		if len(children) < 2 {
			break
		}
		switch index := part(1); index {
		case "2":
			return htMathSymbolTerms['√'].text(lang) + " " + htGroupMath(part(0))
		case "3":
			return htMathSymbolTerms['∛'].text(lang) + " " + htGroupMath(part(0))
		case "4":
			return htMathSymbolTerms['∜'].text(lang) + " " + htGroupMath(part(0))
		default:
			return htMathTerm("root", lang, "{n}", htGroupMath(index), "{f}", htGroupMath(part(0)))
		}
	case "msub", "msup", "msubsup", "munder", "mover", "munderover":
		if len(children) >= 2 {
			return htMathScriptsToText(node.Data, children, lang)
		}
	case "mfenced":
		return htMathFencedToText(node, children, lang)
	case "mtable":
		return htMathTableToText(children, lang)
	}
	return htMathChildrenToText(node, lang)
}

func htMathScriptsToText(name string, children []*html.Node, lang string) string {
	base := htLinearMath(children[0])
	parts := make([]string, len(children))
	for i := range children {
		parts[i] = htMathNodeToText(children[i], lang)
	}
	if utf8.RuneCountInString(base) == 1 && strings.Contains(htIntegralSymbols, base) {
		// The sentence of an integral depends on the text around it, so it is
		// written later by htConvertIntegrals.
		switch {
		case len(parts) >= 3:
			return base + "_{" + parts[1] + "}^{" + parts[2] + "}"
		case name == "msub" || name == "munder":
			return base + "_{" + parts[1] + "}"
		default:
			return base + "^{" + parts[1] + "}"
		}
	}
	if base == "lim" || (utf8.RuneCountInString(base) == 1 && strings.Contains(htLargeSymbols, base)) {
		switch {
		case len(parts) >= 3:
			return htDescribeBounds(base, parts[1], parts[2], lang)
		case name == "msub" || name == "munder":
			return htDescribeBounds(base, parts[1], "", lang)
		default:
			return htDescribeBounds(base, "", parts[1], lang)
		}
	}

	script := htLinearMath(children[1])
	switch name {
	case "msup":
		if parts[1] == "" {
			return parts[0]
		}
		if parts[0] == "" {
			return parts[1]
		}
		if strings.Trim(script, "′'") == "" || script == "″" || script == "‴" {
			return htDescribePrime(parts[0], htPrimeOrder(script), lang)
		}
		return htGroupMath(parts[0]) + htPowerWords(parts[1], lang)
	case "mover":
		switch script {
		case "→", "⃗", "⇀":
			return htMathTerm("vector", lang) + " " + parts[0]
		case "¯", "‾", "̅", "―":
			return htMathTerm("bar", lang) + " " + parts[0]
		case "˙", "̇", ".":
			return htMathTerm("time_derivative", lang, "{f}", parts[0])
		case "¨", "̈", "..":
			return htMathTerm("second_time_derivative", lang, "{f}", parts[0])
		}
		return parts[0] + " " + htMathTerm("overscript", lang) + " " + htGroupMath(parts[1])
	}

	result := parts[0] + " " + htMathTerm("subscript", lang) + " " + htGroupMath(parts[1])
	if len(parts) >= 3 && name == "msubsup" {
		return result + htPowerWords(parts[2], lang)
	}
	if len(parts) >= 3 {
		return result + " " + htMathTerm("overscript", lang) + " " + htGroupMath(parts[2])
	}
	return result
}

func htMathFencedToText(node *html.Node, children []*html.Node, lang string) string {
	attribute := func(key string, fallback string) string {
		if value, ok := htNodeAttribute(node, key); ok {
			return strings.TrimSpace(value)
		}
		return fallback
	}
	opening, closing := attribute("open", "("), attribute("close", ")")
	separators := []rune(strings.Join(strings.Fields(attribute("separators", ",")), ""))

	value := ""
	for i, child := range children {
		if i > 0 && len(separators) > 0 {
			value += string(separators[min(i-1, len(separators)-1)])
		}
		if i > 0 {
			value += " "
		}
		value += htMathNodeToText(child, lang)
	}

	switch opening + closing {
	case "||":
		return htMathTerm("absolute", lang) + " (" + value + ")"
	case "‖‖":
		return htMathTerm("norm", lang) + " (" + value + ")"
	case "⌊⌋":
		return htMathTerm("floor", lang) + " (" + value + ")"
	case "⌈⌉":
		return htMathTerm("ceiling", lang) + " (" + value + ")"
	}
	return opening + value + closing
}

func htMathTableToText(rows []*html.Node, lang string) string {
	result := htMathTerm("matrix", lang)
	number := 0
	for _, row := range rows {
		if row.Data != "mtr" && row.Data != "mlabeledtr" {
			continue
		}
		number++
		result += ", " + htMathTerm("row", lang) + " " + strconv.Itoa(number)
		for i, cell := range htElementChildren(row) {
			result += ", " + htMathTerm("column", lang) + " " + strconv.Itoa(i+1) + ", " + htMathNodeToText(cell, lang)
		}
	}
	return result + ", " + htMathTerm("end_matrix", lang)
}

var (
	htFootnoteMarkRegex    = regexp.MustCompile(`^\s*(?:\[\s*[\d,;\s]+\]\s*)+$`)
	htFootnoteNumberRegex  = regexp.MustCompile(`\d+`)
	htFootnoteNameRegex    = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(?:footnote|foot-note|citation|noteref)(?:[^a-z0-9]|$)`)
	htOrdinalSuffixRegex   = regexp.MustCompile(`^(?:st|nd|rd|th|er|[oaºª])$`)
	htScriptBaseRegex      = regexp.MustCompile(`(?:^|[^\p{L}])(?:\p{L}{1,3}|\d+|\))$`)
	htLimitsBaseRegex      = regexp.MustCompile(`[` + htLargeSymbols + `](?:[_^]\{[^{}\n]*\})?$`)
	htSuperscriptTextRegex = regexp.MustCompile(`^[+−-]?\d+$|^n$`)
)

// htIsFootnoteReference recognizes a superscript that points to a note: an
// explicit class, id or role, or a link to another part of the page.
func htIsFootnoteReference(node *html.Node) bool {
	for candidate, depth := node, 0; candidate != nil && depth < 2; candidate, depth = candidate.Parent, depth+1 {
		for _, key := range []string{"class", "id", "role"} {
			if value, ok := htNodeAttribute(candidate, key); ok && htFootnoteNameRegex.MatchString(value) {
				return true
			}
		}
	}
	for _, child := range htElementChildren(node) {
		if href, _ := htNodeAttribute(child, "href"); child.Data == "a" && strings.HasPrefix(href, "#") {
			return true
		}
	}
	return false
}

var (
	htToSuperscript = strings.NewReplacer("0", "⁰", "1", "¹", "2", "²", "3", "³", "4", "⁴", "5", "⁵", "6", "⁶", "7", "⁷", "8", "⁸", "9", "⁹", "+", "⁺", "-", "⁻", "−", "⁻", "n", "ⁿ")
	htToSubscript   = strings.NewReplacer("0", "₀", "1", "₁", "2", "₂", "3", "₃", "4", "₄", "5", "₅", "6", "₆", "7", "₇", "8", "₈", "9", "₉")
)

// htScriptElementToText reads the HTML elements <sup> and <sub>. written is the
// text before the element. When glued is true the result belongs to the last
// word of it ("H" + "₂"), and the notation conversions give its meaning later.
func htScriptElementToText(node *html.Node, content string, written string, lang string) (result string, glued bool) {
	content = strings.TrimSpace(content)
	if node.Data == "sup" && (htFootnoteMarkRegex.MatchString(content) || htIsFootnoteReference(node)) {
		numbers := htFootnoteNumberRegex.FindAllString(content, -1)
		if len(numbers) == 0 {
			return content, false
		}
		for i := range numbers {
			numbers[i] = htDomainTerm("footnote", lang) + " " + numbers[i]
		}
		return strings.Join(numbers, ", "), false
	}

	// The element must touch the text before it.
	previous := node.PrevSibling
	isAttached := previous != nil && written != "" && !strings.HasSuffix(written, "\n")
	if isAttached && previous.Type == html.TextNode {
		last, size := utf8.DecodeLastRuneInString(previous.Data)
		isAttached = size > 0 && !unicode.IsSpace(last)
	}
	if !isAttached {
		return content, false
	}

	if htLimitsBaseRegex.MatchString(written) && content != "" && !strings.ContainsAny(content, "{}\n") {
		// The limits of an integral or a sum: "∫<sub>0</sub><sup>1</sup>".
		if node.Data == "sub" {
			return "_{" + content + "}", true
		}
		return "^{" + content + "}", true
	}

	last := written[len(written)-1]
	if node.Data == "sup" && last >= '0' && last <= '9' && htOrdinalSuffixRegex.MatchString(content) {
		return strings.NewReplacer("o", "º", "a", "ª").Replace(content), true
	}
	isDigits := content != "" && strings.Trim(content, "0123456789") == ""
	if node.Data == "sub" {
		if isDigits {
			return htToSubscript.Replace(content), true
		}
		if htScriptBaseRegex.MatchString(written) && content != "" && !strings.ContainsAny(content, " \n") {
			return " " + htMathTerm("subscript", lang) + " " + content, true
		}
		return content, false
	}
	// "history²" is a note; "mc²" and "10²" are powers.
	if !htScriptBaseRegex.MatchString(written) || content == "" {
		return content, false
	}
	if htSuperscriptTextRegex.MatchString(content) {
		return htToSuperscript.Replace(content), true
	}
	if strings.Trim(content, "+−-") == "" {
		return htToSuperscript.Replace(content), true
	}
	return htPowerWords(content, lang), true
}
