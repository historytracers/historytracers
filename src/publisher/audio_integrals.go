// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// This file reads integrals as sentences: "∫_0^1 x² dx" is "the integral from
// 0 to 1 of x² with respect to x". The powers, fractions and Greek letters that
// stay in the sentence become words in the next steps of the conversion.

var htIntegralTerms = htMathTemplates{
	"article":         {"the", "la", "a"},
	"from_to":         {"from {l} to {u}", "desde {l} hasta {u}", "de {l} até {u}"},
	"from":            {"from {l}", "desde {l}", "a partir de {l}"},
	"up_to":           {"up to {u}", "hasta {u}", "até {u}"},
	"over":            {"over {l}", "sobre {l}", "sobre {l}"},
	"along":           {"along {l}", "a lo largo de {l}", "ao longo de {l}"},
	"of":              {"of", "de", "de"},
	"respect":         {"with respect to {v}", "con respecto a {v}", "em relação a {v}"},
	"respect_several": {"with respect to {v}", "con respecto a las variables {v}", "em relação às variáveis {v}"},
	"area":            {"with respect to the area", "con respecto al área", "em relação à área"},
	"volume":          {"with respect to the volume", "con respecto al volumen", "em relação ao volume"},
	"surface":         {"with respect to the surface area", "con respecto al área de la superficie", "em relação à área da superfície"},
	"scalar_product":  {"in scalar product with the differential of {v}", "en producto escalar con el diferencial de {v}", "em produto escalar com o diferencial de {v}"},
}

const (
	htIntegralSymbols   = "∫∬∭∮∯∰"
	htIntegralVariables = `[xyztuvwrspqmlθφϕρτλσξηωAVS]`
	htIntegralLower     = `(?:_\s*(` + htMathBound + `(?:/\d+)?)|([₀₁₂₃₄₅₆₇₈₉₊₋]+))`
	htIntegralUpper     = `(?:\^\s*(` + htMathBound + `(?:/\d+)?)|([⁰¹²³⁴⁵⁶⁷⁸⁹⁺⁻ⁿ]+))`
)

var (
	htIntegralLowerFirstRegex = regexp.MustCompile(`^\s*` + htIntegralLower + `?\s*` + htIntegralUpper + `?\s*`)
	htIntegralUpperFirstRegex = regexp.MustCompile(`^\s*` + htIntegralUpper + `\s*` + htIntegralLower + `\s*`)
	// "xdx" and "dxdy" are written without spaces, so up to two letters can
	// come before the differential; the rest of the word is checked in Go.
	htIntegralDifferentialRegex = regexp.MustCompile(`[dⅆ](` + htIntegralVariables + `)`)
	htIntegralDenominatorRegex  = regexp.MustCompile(`^\s*/\s*(√?(?:\([^()\n]*\)|[\p{L}\d]+(?:\([^()\n]*\))?)[⁰¹²³⁴⁵⁶⁷⁸⁹]*)`)
	htIntegralNextTermRegex     = regexp.MustCompile(`^\s*([+−-])\s*`)
	htIntegralExponentRegex     = regexp.MustCompile(`\^\{([^{}\n]*)\}`)
	htIntegralFunctionRegex     = regexp.MustCompile(`([fghpqsuvwEFGHPQRVφψ]) ?\( ?((?:\p{L}|\d+)(?: ?, ?(?:\p{L}|\d+))*) ?\)`)
	htIntegralNamedRegex        = regexp.MustCompile(`\b(sin|sen|cos|tan|ln|log|exp) (\d*` + htMathLetter + `)`)
	htCoefficientRegex          = regexp.MustCompile(`(\d)(\p{L})`)
	htContractionRegex          = regexp.MustCompile(`(?:^|\s)(?:de|em|por) a integral`)
	htSeparatedDifferential     = regexp.MustCompile(`([dⅆ]) (` + htIntegralVariables + `)`)
	htFractionDifferential      = regexp.MustCompile(`^(?:(.*[^\p{L}]))?[dⅆ] ?(` + htIntegralVariables + `)$`)
)

func htIntegralTerm(key string, lang string, values ...string) string {
	return strings.NewReplacer(values...).Replace(htIntegralTerms[key].text(lang))
}

// htJoinWithAnd writes "x, y and z".
func htJoinWithAnd(items []string, lang string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	last := len(items) - 1
	return strings.Join(items[:last], ", ") + " " + htMathTerm("and", lang) + " " + items[last]
}

// htIntegralEnd finds where the expression of an integral has to finish: the
// end of a clause or an equality outside parentheses.
func htIntegralEnd(text string) int {
	depth := 0
	for i, r := range text {
		switch r {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				return i
			}
			depth--
		case '=', '≈', ';', '\n':
			if depth == 0 {
				return i
			}
		case ',', '.':
			if depth == 0 && (i+1 == len(text) || text[i+1] == ' ') {
				return i
			}
		}
	}
	return len(text)
}

// htFindDifferential returns the position of the first "dx" and its variable.
func htFindDifferential(text string) (start int, end int, variable string) {
	for _, match := range htIntegralDifferentialRegex.FindAllStringSubmatchIndex(text, -1) {
		after := text[match[1]:]
		isFollowedByAnother := false
		if next := htIntegralDifferentialRegex.FindStringIndex(after); next != nil && next[0] == 0 {
			isFollowedByAnother = true
		}
		if htStartsWithWord(after) && !isFollowedByAnother {
			continue
		}
		if utf8.RuneCountInString(htLastWord(text[:match[0]])) > 2 {
			continue
		}
		return match[0], match[1], text[match[2]:match[3]]
	}
	return -1, -1, ""
}

// htIntegralOperand prepares the function that is integrated. An integral
// without a function ("∫ dx") integrates the number 1.
func htIntegralOperand(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return "1"
	}
	text = htIntegralExponentRegex.ReplaceAllStringFunc(text, func(match string) string {
		return "^" + htGroupMath(strings.TrimSpace(match[2:len(match)-1]))
	})
	text = strings.NewReplacer("/", " ÷ ", "-", " − ").Replace(text)
	text = strings.Join(strings.Fields(text), " ")
	// "cos θ" and "cos(θ)" are the same function.
	text = htReplaceWithContext(text, htIntegralNamedRegex, func(groups []string, _ string, after string) (string, bool) {
		return groups[1] + "(" + groups[2] + ")", !htStartsWithWord(after) && !strings.HasPrefix(after, "(")
	})
	return strings.ReplaceAll(text, "( −", "(−")
}

func htDescribeIntegralLimits(operator string, lower string, upper string, lang string) string {
	trim := func(limit string) string {
		limit = strings.TrimSpace(strings.Trim(strings.TrimSpace(limit), "{}"))
		if htIsFullyParenthesized(limit) {
			limit = limit[1 : len(limit)-1]
		}
		if set, ok := htNumberSets[limit]; ok {
			return set.text(lang)
		}
		return strings.NewReplacer("-", "−", "/", " ÷ ").Replace(limit)
	}
	lower, upper = trim(lower), trim(upper)

	key := "from_to"
	switch {
	case lower == "" && upper == "":
		return ""
	case lower == "":
		key = "up_to"
	case upper == "" && strings.Contains(lower, "="):
		key = "from"
	case upper == "" && operator == "∮":
		key = "along"
	case upper == "":
		key = "over"
	}
	return " " + htIntegralTerm(key, lang, "{l}", lower, "{u}", upper)
}

// htDescribeDifferentials reads "dx dy" as "with respect to x and y".
func htDescribeDifferentials(operator string, variables []string, lang string) string {
	if len(variables) == 1 && operator != "∫" && operator != "∮" {
		switch variables[0] {
		case "A":
			return htIntegralTerm("area", lang)
		case "V":
			return htIntegralTerm("volume", lang)
		case "S":
			return htIntegralTerm("surface", lang)
		}
	}
	key := "respect"
	if len(variables) > 1 {
		key = "respect_several"
	}
	return htIntegralTerm(key, lang, "{v}", htJoinWithAnd(variables, lang))
}

// htReadIntegral reads the integral at the start of the text. It returns the
// operator, the sentence after the name of the operator, and the text that
// does not belong to the integral. The sentence is empty when nothing can be
// said about the symbol.
func htReadIntegral(text string, lang string) (operator string, sentence string, rest string) {
	symbol, size := utf8.DecodeRuneInString(text)
	operator, rest = string(symbol), text[size:]
	if operator == "∫" {
		for _, repeated := range []string{"∬", "∭"} {
			trimmed := strings.TrimLeft(rest, " ")
			if !strings.HasPrefix(trimmed, "∫") {
				break
			}
			operator, rest = repeated, trimmed[len("∫"):]
		}
	}

	var lower, upper string
	if limits := htIntegralUpperFirstRegex.FindStringSubmatch(rest); limits != nil {
		upper, lower = limits[1]+htScriptDigits.Replace(limits[2]), limits[3]+htScriptDigits.Replace(limits[4])
		rest = rest[len(limits[0]):]
	} else if limits := htIntegralLowerFirstRegex.FindStringSubmatch(rest); limits != nil {
		lower, upper = limits[1]+htScriptDigits.Replace(limits[2]), limits[3]+htScriptDigits.Replace(limits[4])
		rest = rest[len(limits[0]):]
	}
	limits := htDescribeIntegralLimits(operator, lower, upper, lang)
	of := " " + htIntegralTerm("of", lang) + " "

	scope := rest[:htIntegralEnd(rest)]
	start, end, variable := htFindDifferential(scope)
	inner := strings.IndexAny(scope, htIntegralSymbols)
	if inner >= 0 && (start < 0 || inner < start) {
		// An integral inside another: the first differential belongs to it.
		name, innerSentence, innerRest := htReadIntegral(rest[inner:], lang)
		if innerSentence == "" {
			return operator, "", text[size:]
		}
		sentence = limits + of
		if factor := strings.TrimSpace(rest[:inner]); factor != "" {
			sentence += htIntegralOperand(factor) + " × "
		}
		sentence = htContractArticle(sentence+htNameIntegral(name, lang), lang) + innerSentence
		trimmed := strings.TrimLeft(innerRest, " ")
		if start, end, variable := htFindDifferential(trimmed); start == 0 {
			sentence += ", " + htDescribeDifferentials(operator, []string{variable}, lang)
			innerRest = trimmed[end:]
		}
		return operator, sentence, innerRest
	}
	if start < 0 {
		if limits == "" {
			return operator, "", text[size:]
		}
		return operator, limits + of, rest
	}

	maximum := map[string]int{"∬": 2, "∭": 3, "∯": 2, "∰": 3}[operator]
	sentence = limits + of
	for {
		operand := strings.TrimSpace(rest[:start])
		variables := []string{variable}
		rest = rest[end:]
		for len(variables) < maximum {
			trimmed := strings.TrimLeft(rest, " ")
			next, nextEnd, nextVariable := htFindDifferential(trimmed)
			if next != 0 {
				break
			}
			variables = append(variables, nextVariable)
			rest = trimmed[nextEnd:]
		}

		vector := strings.TrimRight(operand, "·⋅ ")
		if vector != operand && vector != "" {
			sentence += htIntegralOperand(vector) + " " + htIntegralTerm("scalar_product", lang, "{v}", htJoinWithAnd(variables, lang))
		} else {
			operand = htIntegralOperand(operand)
			// "∫ dx/x" is another way to write "∫ 1/x dx".
			if denominator := htIntegralDenominatorRegex.FindStringSubmatch(rest); denominator != nil {
				operand = htGroupMath(operand) + " ÷ " + htIntegralOperand(denominator[1])
				rest = rest[len(denominator[0]):]
			}
			sentence += operand + " " + htDescribeDifferentials(operator, variables, lang)
		}

		// "∮ P dx + Q dy" has one differential for each term.
		sign := htIntegralNextTermRegex.FindStringSubmatch(rest)
		if sign == nil {
			break
		}
		following := rest[len(sign[0]):]
		scope = following[:htIntegralEnd(following)]
		start, end, variable = htFindDifferential(scope)
		if start < 0 || strings.ContainsAny(scope[:start], htIntegralSymbols) {
			break
		}
		sentence += " " + strings.ReplaceAll(sign[1], "-", "−") + " "
		rest = following
	}
	return operator, sentence, rest
}

func htNameIntegral(operator string, lang string) string {
	symbol, _ := utf8.DecodeRuneInString(operator)
	return htIntegralTerm("article", lang) + " " + htMathSymbolTerms[symbol].text(lang)
}

// htContractArticle writes the Portuguese "de a integral" as "da integral".
func htContractArticle(text string, lang string) string {
	if lang != "pt-BR" {
		return text
	}
	return htContractionRegex.ReplaceAllStringFunc(text, func(match string) string {
		contraction := map[string]string{"de": "da", "em": "na", "por": "pela"}
		parts := strings.Fields(match)
		return match[:strings.Index(match, parts[0])] + contraction[parts[0]] + " integral"
	})
}

var htIntegralArticles = htStringSet("the an la una a uma da na à pela")

// htConvertIntegrals reads the integrals of a line.
func htConvertIntegrals(line string, lang string) string {
	if !strings.ContainsAny(line, htIntegralSymbols) {
		return line
	}

	var builder strings.Builder
	found := false
	for {
		index := strings.IndexAny(line, htIntegralSymbols)
		if index < 0 {
			break
		}
		builder.WriteString(line[:index])
		operator, sentence, rest := htReadIntegral(line[index:], lang)
		if sentence == "" {
			// A symbol alone ("the sign ∫") only has its name.
			builder.WriteString(operator)
			line = rest
			continue
		}
		found = true

		written := strings.TrimRight(builder.String(), " ")
		symbol, _ := utf8.DecodeRuneInString(operator)
		name := htMathSymbolTerms[symbol].text(lang)
		separator := ""
		if htEndsWithWord(written) || strings.HasSuffix(written, ")") {
			separator = " "
		}
		previous := strings.ToLower(htLastWord(written))
		switch {
		case strings.HasSuffix(strings.ToLower(written), name):
			// "The integral ∫ x dx": the text already names it.
			builder.Reset()
			builder.WriteString(written + sentence)
		case htIntegralArticles[previous]:
			builder.Reset()
			builder.WriteString(written + " " + name + sentence)
		default:
			if strings.HasSuffix(builder.String(), " ") {
				separator = ""
			}
			text := htContractArticle(builder.String()+separator+htNameIntegral(operator, lang), lang)
			builder.Reset()
			builder.WriteString(text + sentence)
		}
		builder.WriteString(htSpaceBefore(rest))
		line = rest
	}
	builder.WriteString(line)
	if !found {
		return builder.String()
	}

	// "2x" is "2 x". The space does not break, because "2 x 3" with an ordinary
	// space is a multiplication.
	line = htReplaceWithContext(builder.String(), htCoefficientRegex, func(groups []string, _ string, after string) (string, bool) {
		return groups[1] + "\u00a0" + groups[2], !htStartsWithWord(after)
	})

	// "F(b) − F(a)" is "F of b − F of a".
	return htReplaceWithContext(line, htIntegralFunctionRegex, func(groups []string, before string, after string) (string, bool) {
		if htEndsWithWord(before) {
			return "", false
		}
		arguments := strings.Split(groups[2], ",")
		for i := range arguments {
			arguments[i] = strings.TrimSpace(arguments[i])
		}
		return groups[1] + " " + htIntegralTerm("of", lang) + " " + htJoinWithAnd(arguments, lang) + htSpaceBefore(after), true
	})
}

// htJoinDifferentials writes the MathML tokens "d x" as "dx".
func htJoinDifferentials(text string) string {
	return htReplaceWithContext(text, htSeparatedDifferential, func(groups []string, before string, after string) (string, bool) {
		return "d" + groups[2], !htEndsWithWord(before) && !htStartsWithWord(after)
	})
}
