// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// This file converts legal, chemical, financial, scientific, medical and
// editorial notation into words that a text-to-speech engine can read. Common
// notation rules can misread History Tracers texts (e.g. "Structure 10L-26" or
// "300 A.E.C."), so they have additional guards.

var (
	htNotationAmount = `[0-9]+(?:[.,][0-9]+)*`
	htNotationRoman  = `[IVXLCDM]{1,10}`

	htURLRegex         = regexp.MustCompile(`\b(?:https?://|www\.)[^\s<>"']+`)
	htEmailRegex       = regexp.MustCompile(`[\p{L}\d._%+\-]+@[\p{L}\d\-]+(?:\.[\p{L}\d\-]+)+`)
	htIPRegex          = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	htWindowsPathRegex = regexp.MustCompile(`\b[A-Za-z]:\\[^\s<>"']+`)
	htUnixPathRegex    = regexp.MustCompile(`/(?:[^\s<>"'/]+/)+[^\s<>"'/]*\.[A-Za-z0-9]{1,10}\b`)
	htLocalDateRegex   = regexp.MustCompile(`\b\d{1,2}(?:/\d{1,2}/|-\d{1,2}-)\d{4}\b`)
	htISODateRegex     = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)
	htURLPieceRegex    = regexp.MustCompile(`[\p{L}\p{N}]+|.`)

	htCurrencySymbol      = `R\$|US\$|[$€£¥₹₽₩₺¢]`
	htCurrencyScale       = `(?:\s+(?P<scale>thousand|million|billion|trillion|mil|millón|millones|milhão|milhões|bilhão|bilhões|trilhão|trilhões)\b)?`
	htAccountingRegex     = regexp.MustCompile(`\(\s*(?:(` + htCurrencySymbol + `)\s*(` + htNotationAmount + `)|(` + htNotationAmount + `)\s*(` + htCurrencySymbol + `))\s*\)`)
	htCurrencyRangeRegex  = regexp.MustCompile(`(` + htCurrencySymbol + `)?\s?(` + htNotationAmount + `)\s*[–—-]\s*(` + htCurrencySymbol + `)?\s?(` + htNotationAmount + `)`)
	htCurrencyPrefixRegex = regexp.MustCompile(`(` + htCurrencySymbol + `)\s*(` + htNotationAmount + `)` + htCurrencyScale)
	htCurrencySuffixRegex = regexp.MustCompile(`(` + htNotationAmount + `)\s*([€£¥₹₽₩₺¢])`)

	htCoordinateRegex          = regexp.MustCompile(`(` + htNotationAmount + `)\s*°\s*(NE|NW|SE|SW|NO|SO|N|S|E|W|O|L)\b`)
	htNegativeTemperatureRegex = regexp.MustCompile(`(^|[\s(])-(` + htNotationAmount + `\s*[°℃℉])`)

	htArticleRegex     = regexp.MustCompile(`\b[Aa]rt\.\s*(\d{1,6}(?:\.?[ºª])?|` + htNotationRoman + `\b)`)
	htIncisoRegex      = regexp.MustCompile(`\b[Ii]nc\.\s*(` + htNotationRoman + `)\b`)
	htAlineaRegex      = regexp.MustCompile(`\bal\.\s*([a-z])\b`)
	htNumberAbbrRegex  = regexp.MustCompile(`(?:\b[Nn]\.\s?º|\b[Nn]º|\bNo\.|\bNr\.)[ \t]*(\d)`)
	htPageRegex        = regexp.MustCompile(`\b([Pp]{1,2})\.\s*(\d)`)
	htLegalSymbolRegex = regexp.MustCompile(`§§|§|¶¶|¶`)
	htRomanValueRegex  = regexp.MustCompile(`[ \t](` + htNotationRoman + `)\b`)
	htOrdinalRegex     = regexp.MustCompile(`(\d{1,3})\.?([ºª])`)

	htFormulaRegex = regexp.MustCompile(`([0-9]{0,2})((?:[A-Z][a-z]?[0-9₀-₉]*|\((?:[A-Z][a-z]?[0-9₀-₉]*)+\)[0-9₀-₉]+)+)([⁰¹²³⁴⁵⁶⁷⁸⁹]*[⁺⁻])?`)
	htAtomRegex    = regexp.MustCompile(`[A-Z][a-z]?|[0-9]+`)

	htNumberChainRegex = regexp.MustCompile(`(\d+(?:[.,]\d+)*)(%?)(\s*[–—-]\s*)(\d+(?:[.,]\d+)*)((?:\s*[–—-]\s*\d+)*)`)
	htBeforeEraRegex   = regexp.MustCompile(`^\s*(?:BCE|B\.\s?C|BC\b|A\.\s?E\.\s?C|[Aa]\.\s?C|AEC\b)`)

	htDimensionRegex      = regexp.MustCompile(`(\d\s*(?:mm|cm|km|m))\s*x\s*(\d)`)
	htFigureLabelRegex    = regexp.MustCompile(`(?i)(?:\bfig\w*\.?|\btab\w*\.?|\bstruct\w*|\bestr\w*|\bplate|\bl[âá]mina|\bphoto|\bfoto|\bcol\.|\bpart\w*)\s*$`)
	htBasisPointsRegex    = regexp.MustCompile(`(` + htNotationAmount + `)\s*bps\b`)
	htFinanceContextRegex = regexp.MustCompile(`(?i)\b(?:rate|interest|yield|basis|taxa|juros|rendimento|tasa|rendimiento)\b|\binterés`)
	htNetworkContextRegex = regexp.MustCompile(`(?i)\b(?:bandwidth|network|rede|largura|red|ancho)\b`)

	htMedicalContextRegex = regexp.MustCompile(`(?i)\b(?:mg|mcg|ml|dose|doses|dosage|dosagem|dosis|tablets?|comprimidos?|pastillas?|prescription|medication)\b|[µμ]g\b`)
	htMedicalMassRegex    = regexp.MustCompile(`\d\s*(?:mg|mcg|[µμ]g|m[lL]|g)\b`)
	htMedicalAbbrRegex    = regexp.MustCompile(`\b(BID|TID|QID|PRN|PO|IV|IM|Rx)\b`)

	htApproximatelyRegex = regexp.MustCompile(`\bca\.\s*(\d)`)
	// An era is read only after a year, a century or a millennium: "Washington,
	// D.C." is a place, and "A.E.C. (Antes da Era Comum)" explains the letters.
	htEraRegex = regexp.MustCompile(`(\d|\b[IVXLC]+|(?i:\b(?:century|centuries|millennium|millennia|milenios?|milênios?|siglos?|séculos?)))[ \t]*` +
		`\b(B\.\s?C\.\s?E|B\.\s?E\.\s?C|[Aa]\.\s?E\.\s?C|BCE|AEC|C\.\s?E|E\.\s?C|CE|B\.\s?C|[Aa]\.\s?C|BC|[Dd]\.\s?C|A\.\s?D|AD)\b(\.?)`)
	htEtceteraRegex = regexp.MustCompile(`\betc\.(\s+\p{Lu})?`)
	htIdemRegex     = regexp.MustCompile(`(^|[(;,]\s*)[Ii]d\.`)

	htCodeNameRegex    = regexp.MustCompile(`\b(C\+\+|C#|F#)`)
	htHashNumberRegex  = regexp.MustCompile(`(^|[\s(])#(\d+)\b`)
	htHashtagRegex     = regexp.MustCompile(`(^|[\s(])#(\p{L}[\p{L}\d_]*)`)
	htHandleRegex      = regexp.MustCompile(`(^|[\s(])@(\p{L})`)
	htAmpersandRegex   = regexp.MustCompile(`(\s)&(\s)`)
	htBulletStartRegex = regexp.MustCompile(`^(\s*)[•◦]\s*`)
	htBulletRegex      = regexp.MustCompile(`\s*[•◦]\s*`)
	htMiddleDotRegex   = regexp.MustCompile(`([\p{L}\p{N}.)])\s+·\s+([\p{L}\p{N}(])`)
	htSpacesRegex      = regexp.MustCompile(`[ \t]{2,}`)

	htPercentRegex = regexp.MustCompile(`(\d)\s?%`)
)

const (
	htTokenFirst = '\uE100'
	htTokenLast  = '\uF8FF'
	// htOperators marks a line as an expression, where a hyphen or a slash
	// between numbers can be an arithmetic operator.
	htOperators = "=<>+^×÷√∑∫∬∭∮∯∰≈≠≤≥*"
)

var htDomainTerms = map[string]htAudioTerm{
	"before_common_era": {"before the common era", "antes de la era común", "antes da era comum"},
	"common_era":        {"of the common era", "de la era común", "da era comum"},
	"before_christ":     {"before Christ", "antes de Cristo", "antes de Cristo"},
	"after_christ":      {"after Christ", "después de Cristo", "depois de Cristo"},
	"section":           {"section", "párrafo", "parágrafo"},
	"sections":          {"sections", "párrafos", "parágrafos"},
	"paragraph":         {"paragraph", "párrafo", "parágrafo"},
	"paragraphs":        {"paragraphs", "párrafos", "parágrafos"},
	"article":           {"article", "artículo", "artigo"},
	"inciso":            {"item", "inciso", "inciso"},
	"alinea":            {"subitem", "inciso", "alínea"},
	"number":            {"number", "número", "número"},
	"page":              {"page", "página", "página"},
	"pages":             {"pages", "páginas", "páginas"},
	"footnote":          {"footnote", "nota al pie", "nota de rodapé"},
	"to":                {"to", "a", "a"},
	"of":                {"", "de", "de"},
	"and":               {"and", "y", "e"},
	"minus":             {"minus", "menos", "menos"},
	"plus":              {"plus", "más", "mais"},
	"percent":           {"percent", "por ciento", "por cento"},
	"degrees":           {"degrees", "grados", "graus"},

	"twice_daily":      {"twice a day", "dos veces al día", "duas vezes ao dia"},
	"thrice_daily":     {"three times a day", "tres veces al día", "três vezes ao dia"},
	"four_times_daily": {"four times a day", "cuatro veces al día", "quatro vezes ao dia"},
	"as_needed":        {"as needed", "cuando sea necesario", "quando necessário"},
	"by_mouth":         {"by mouth", "por vía oral", "por via oral"},
	"intravenously":    {"intravenously", "por vía intravenosa", "por via intravenosa"},
	"intramuscularly":  {"intramuscularly", "por vía intramuscular", "por via intramuscular"},
	"prescription":     {"prescription", "prescripción", "prescrição"},

	"and_so_on":     {"and so on", "y así sucesivamente", "e assim por diante"},
	"the_same":      {"the same", "el mismo", "o mesmo"},
	"approximately": {"approximately", "aproximadamente", "aproximadamente"},
	"basis_points":  {"basis points", "puntos básicos", "pontos-base"},
	"bits_second":   {"bits per second", "bits por segundo", "bits por segundo"},
	"hashtag":       {"hashtag", "hashtag", "hashtag"},
	"at":            {"at", "arroba", "arroba"},
	"sharp":         {"sharp", "sostenido", "sustenido"},
	"plus_sign":     {"plus sign", "signo más", "sinal de mais"},

	"N":  {"north", "norte", "norte"},
	"S":  {"south", "sur", "sul"},
	"E":  {"east", "este", "leste"},
	"W":  {"west", "oeste", "oeste"},
	"NE": {"northeast", "noreste", "nordeste"},
	"NW": {"northwest", "noroeste", "noroeste"},
	"SE": {"southeast", "sureste", "sudeste"},
	"SW": {"southwest", "suroeste", "sudoeste"},
}

func htDomainTerm(key string, lang string) string {
	return htDomainTerms[key].text(lang)
}

var htScholarlyTerms = []struct {
	mark string
	re   *regexp.Regexp
	term htAudioTerm
}{
	{".g.", regexp.MustCompile(`\b[Ee]\.g\.`), htAudioTerm{"for example", "por ejemplo", "por exemplo"}},
	{".e.", regexp.MustCompile(`\b[Ii]\.e\.`), htAudioTerm{"that is", "es decir", "isto é"}},
	{"f.", regexp.MustCompile(`\b[Cc]f\.`), htAudioTerm{"compare", "compare", "compare"}},
	{"bid.", regexp.MustCompile(`\b[Ii]bid\.`), htAudioTerm{"in the same place", "en el mismo lugar", "no mesmo lugar"}},
	{"cit.", regexp.MustCompile(`\b[Oo]p\. cit\.`), htAudioTerm{"in the cited work", "en la obra citada", "na obra citada"}},
	{"cit.", regexp.MustCompile(`\b[Ll]oc\. cit\.`), htAudioTerm{"in the cited place", "en el lugar citado", "no lugar citado"}},
	{"vs.", regexp.MustCompile(`\bvs\.`), htAudioTerm{"versus", "contra", "contra"}},
	{"viz.", regexp.MustCompile(`\bviz\.`), htAudioTerm{"namely", "a saber", "a saber"}},
}

// The warning and hazard signs are not here on purpose: in
// History Tracers they are decorative icons (e.g. in the title of the
// "Contradictions" boxes), removed by htRemoveAsiaticCharacters.
var htEditorialSymbols = map[rune]htAudioTerm{
	'†': {"dagger", "daga", "adaga"},
	'‡': {"double dagger", "daga doble", "adaga dupla"},
	'©': {"copyright", "derechos de autor", "direitos autorais"},
	'®': {"registered trademark", "marca registrada", "marca registrada"},
	'™': {"trademark", "marca", "marca"},
	'℗': {"sound recording copyright", "derecho de autor de grabación", "direito autoral de gravação"},
	'¤': {"currency sign", "signo monetario", "sinal de moeda"},
	'‰': {"per mille", "por mil", "por mil"},
	'✓': {"check mark", "marca de verificación", "marca de seleção"},
	'✔': {"check mark", "marca de verificación", "marca de seleção"},
	'✗': {"cross mark", "marca de cruz", "marca de cruz"},
	'✘': {"cross mark", "marca de cruz", "marca de cruz"},
	'✕': {"cross mark", "marca de cruz", "marca de cruz"},
	'♩': {"quarter note", "negra", "semínima"},
	'♪': {"eighth note", "corchea", "colcheia"},
	'♫': {"beamed eighth notes", "corcheas agrupadas", "colcheias agrupadas"},
	'♯': {"sharp", "sostenido", "sustenido"},
	'♭': {"flat", "bemol", "bemol"},
	'♮': {"natural sign", "becuadro", "bequadro"},
	'𝄞': {"treble clef", "clave de sol", "clave de sol"},
}

var htPunctuationTerms = map[string]htAudioTerm{
	".":  {"dot", "punto", "ponto"},
	"/":  {"slash", "barra", "barra"},
	"\\": {"backslash", "barra invertida", "barra invertida"},
	"-":  {"hyphen", "guion", "hífen"},
	"_":  {"underscore", "guion bajo", "sublinhado"},
	":":  {"colon", "dos puntos", "dois-pontos"},
	";":  {"semicolon", "punto y coma", "ponto e vírgula"},
	",":  {"comma", "coma", "vírgula"},
	"?":  {"question mark", "signo de interrogación", "ponto de interrogação"},
	"!":  {"exclamation mark", "signo de exclamación", "ponto de exclamação"},
	"=":  {"equals sign", "signo igual", "sinal de igual"},
	"&":  {"ampersand", "y comercial", "e comercial"},
	"+":  {"plus sign", "signo más", "sinal de mais"},
	"~":  {"tilde", "virgulilla", "til"},
	"%":  {"percent", "por ciento", "por cento"},
	"#":  {"hash", "almohadilla", "cerquilha"},
	"@":  {"at", "arroba", "arroba"},
	"(":  {"open parenthesis", "paréntesis de apertura", "abre parênteses"},
	")":  {"close parenthesis", "paréntesis de cierre", "fecha parênteses"},
	"[":  {"open bracket", "corchete de apertura", "abre colchetes"},
	"]":  {"close bracket", "corchete de cierre", "fecha colchetes"},
	"{":  {"open brace", "llave de apertura", "abre chaves"},
	"}":  {"close brace", "llave de cierre", "fecha chaves"},
}

// htCountedTerm is a noun counted by a number. feminine tells whether the
// Spanish and Portuguese nouns need a feminine number ("duas libras").
type htCountedTerm struct {
	one      htAudioTerm
	many     htAudioTerm
	feminine bool
}

var htCurrencies = map[string]htCountedTerm{
	"$":   {htAudioTerm{"dollar", "dólar", "dólar"}, htAudioTerm{"dollars", "dólares", "dólares"}, false},
	"US$": {htAudioTerm{"US dollar", "dólar estadounidense", "dólar americano"}, htAudioTerm{"US dollars", "dólares estadounidenses", "dólares americanos"}, false},
	"R$":  {htAudioTerm{"Brazilian real", "real brasileño", "real"}, htAudioTerm{"Brazilian reals", "reales brasileños", "reais"}, false},
	"€":   {htAudioTerm{"euro", "euro", "euro"}, htAudioTerm{"euros", "euros", "euros"}, false},
	"£":   {htAudioTerm{"pound", "libra", "libra"}, htAudioTerm{"pounds", "libras", "libras"}, true},
	"¥":   {htAudioTerm{"yen", "yen", "iene"}, htAudioTerm{"yen", "yenes", "ienes"}, false},
	"₹":   {htAudioTerm{"rupee", "rupia", "rúpia"}, htAudioTerm{"rupees", "rupias", "rúpias"}, true},
	"₽":   {htAudioTerm{"ruble", "rublo", "rublo"}, htAudioTerm{"rubles", "rublos", "rublos"}, false},
	"₩":   {htAudioTerm{"won", "won", "won"}, htAudioTerm{"won", "wones", "wons"}, false},
	"₺":   {htAudioTerm{"lira", "lira", "lira"}, htAudioTerm{"lira", "liras", "liras"}, true},
	"¢":   {htAudioTerm{"cent", "centavo", "centavo"}, htAudioTerm{"cents", "centavos", "centavos"}, false},
}

var htUnits = map[string]htCountedTerm{
	"µg":     {htAudioTerm{"microgram", "microgramo", "micrograma"}, htAudioTerm{"micrograms", "microgramos", "microgramas"}, false},
	"mg":     {htAudioTerm{"milligram", "miligramo", "miligrama"}, htAudioTerm{"milligrams", "miligramos", "miligramas"}, false},
	"g":      {htAudioTerm{"gram", "gramo", "grama"}, htAudioTerm{"grams", "gramos", "gramas"}, false},
	"kg":     {htAudioTerm{"kilogram", "kilogramo", "quilograma"}, htAudioTerm{"kilograms", "kilogramos", "quilogramas"}, false},
	"lb":     {htAudioTerm{"pound", "libra", "libra"}, htAudioTerm{"pounds", "libras", "libras"}, true},
	"ml":     {htAudioTerm{"milliliter", "mililitro", "mililitro"}, htAudioTerm{"milliliters", "mililitros", "mililitros"}, false},
	"L":      {htAudioTerm{"liter", "litro", "litro"}, htAudioTerm{"liters", "litros", "litros"}, false},
	"mm":     {htAudioTerm{"millimeter", "milímetro", "milímetro"}, htAudioTerm{"millimeters", "milímetros", "milímetros"}, false},
	"cm":     {htAudioTerm{"centimeter", "centímetro", "centímetro"}, htAudioTerm{"centimeters", "centímetros", "centímetros"}, false},
	"m":      {htAudioTerm{"meter", "metro", "metro"}, htAudioTerm{"meters", "metros", "metros"}, false},
	"km":     {htAudioTerm{"kilometer", "kilómetro", "quilômetro"}, htAudioTerm{"kilometers", "kilómetros", "quilômetros"}, false},
	"s":      {htAudioTerm{"second", "segundo", "segundo"}, htAudioTerm{"seconds", "segundos", "segundos"}, false},
	"h":      {htAudioTerm{"hour", "hora", "hora"}, htAudioTerm{"hours", "horas", "horas"}, true},
	"Hz":     {htAudioTerm{"hertz", "hercio", "hertz"}, htAudioTerm{"hertz", "hercios", "hertz"}, false},
	"kHz":    {htAudioTerm{"kilohertz", "kilohercio", "quilohertz"}, htAudioTerm{"kilohertz", "kilohercios", "quilohertz"}, false},
	"MHz":    {htAudioTerm{"megahertz", "megahercio", "megahertz"}, htAudioTerm{"megahertz", "megahercios", "megahertz"}, false},
	"GHz":    {htAudioTerm{"gigahertz", "gigahercio", "gigahertz"}, htAudioTerm{"gigahertz", "gigahercios", "gigahertz"}, false},
	"V":      {htAudioTerm{"volt", "voltio", "volt"}, htAudioTerm{"volts", "voltios", "volts"}, false},
	"kV":     {htAudioTerm{"kilovolt", "kilovoltio", "quilovolt"}, htAudioTerm{"kilovolts", "kilovoltios", "quilovolts"}, false},
	"A":      {htAudioTerm{"ampere", "amperio", "ampere"}, htAudioTerm{"amperes", "amperios", "amperes"}, false},
	"mA":     {htAudioTerm{"milliampere", "miliamperio", "miliampere"}, htAudioTerm{"milliamperes", "miliamperios", "miliamperes"}, false},
	"W":      {htAudioTerm{"watt", "vatio", "watt"}, htAudioTerm{"watts", "vatios", "watts"}, false},
	"kW":     {htAudioTerm{"kilowatt", "kilovatio", "quilowatt"}, htAudioTerm{"kilowatts", "kilovatios", "quilowatts"}, false},
	"MW":     {htAudioTerm{"megawatt", "megavatio", "megawatt"}, htAudioTerm{"megawatts", "megavatios", "megawatts"}, false},
	"\u03A9": {htAudioTerm{"ohm", "ohmio", "ohm"}, htAudioTerm{"ohms", "ohmios", "ohms"}, false},
	"Pa":     {htAudioTerm{"pascal", "pascal", "pascal"}, htAudioTerm{"pascals", "pascales", "pascals"}, false},
	"kPa":    {htAudioTerm{"kilopascal", "kilopascal", "quilopascal"}, htAudioTerm{"kilopascals", "kilopascales", "quilopascals"}, false},
	"mol":    {htAudioTerm{"mole", "mol", "mol"}, htAudioTerm{"moles", "moles", "mols"}, false},
	"ppm":    {htAudioTerm{"part per million", "parte por millón", "parte por milhão"}, htAudioTerm{"parts per million", "partes por millón", "partes por milhão"}, true},
	"rpm":    {htAudioTerm{"revolution per minute", "revolución por minuto", "rotação por minuto"}, htAudioTerm{"revolutions per minute", "revoluciones por minuto", "rotações por minuto"}, true},
	"dB":     {htAudioTerm{"decibel", "decibelio", "decibel"}, htAudioTerm{"decibels", "decibelios", "decibéis"}, false},
	"kWh":    {htAudioTerm{"kilowatt-hour", "kilovatio-hora", "quilowatt-hora"}, htAudioTerm{"kilowatt-hours", "kilovatios-hora", "quilowatts-hora"}, false},
	"mmHg":   {htAudioTerm{"millimeter of mercury", "milímetro de mercurio", "milímetro de mercúrio"}, htAudioTerm{"millimeters of mercury", "milímetros de mercurio", "milímetros de mercúrio"}, false},
	"km/h":   {htAudioTerm{"kilometer per hour", "kilómetro por hora", "quilômetro por hora"}, htAudioTerm{"kilometers per hour", "kilómetros por hora", "quilômetros por hora"}, false},
	"m/s":    {htAudioTerm{"meter per second", "metro por segundo", "metro por segundo"}, htAudioTerm{"meters per second", "metros por segundo", "metros por segundo"}, false},
	"m/min":  {htAudioTerm{"meter per minute", "metro por minuto", "metro por minuto"}, htAudioTerm{"meters per minute", "metros por minuto", "metros por minuto"}, false},
	"m²":     {htAudioTerm{"square meter", "metro cuadrado", "metro quadrado"}, htAudioTerm{"square meters", "metros cuadrados", "metros quadrados"}, false},
	"m³":     {htAudioTerm{"cubic meter", "metro cúbico", "metro cúbico"}, htAudioTerm{"cubic meters", "metros cúbicos", "metros cúbicos"}, false},
	"cm²":    {htAudioTerm{"square centimeter", "centímetro cuadrado", "centímetro quadrado"}, htAudioTerm{"square centimeters", "centímetros cuadrados", "centímetros quadrados"}, false},
	"cm³":    {htAudioTerm{"cubic centimeter", "centímetro cúbico", "centímetro cúbico"}, htAudioTerm{"cubic centimeters", "centímetros cúbicos", "centímetros cúbicos"}, false},
	"km²":    {htAudioTerm{"square kilometer", "kilómetro cuadrado", "quilômetro quadrado"}, htAudioTerm{"square kilometers", "kilómetros cuadrados", "quilômetros quadrados"}, false},
	"mm²":    {htAudioTerm{"square millimeter", "milímetro cuadrado", "milímetro quadrado"}, htAudioTerm{"square millimeters", "milímetros cuadrados", "milímetros quadrados"}, false},
	"mol/L":  {htAudioTerm{"mole per liter", "mol por litro", "mol por litro"}, htAudioTerm{"moles per liter", "moles por litro", "mols por litro"}, false},
	"g/ml":   {htAudioTerm{"gram per milliliter", "gramo por mililitro", "grama por mililitro"}, htAudioTerm{"grams per milliliter", "gramos por mililitro", "gramas por mililitro"}, false},
	"mg/L":   {htAudioTerm{"milligram per liter", "miligramo por litro", "miligrama por litro"}, htAudioTerm{"milligrams per liter", "miligramos por litro", "miligramas por litro"}, false},
	"mg/ml":  {htAudioTerm{"milligram per milliliter", "miligramo por mililitro", "miligrama por mililitro"}, htAudioTerm{"milligrams per milliliter", "miligramos por mililitro", "miligramas por mililitro"}, false},
	"g/cm³":  {htAudioTerm{"gram per cubic centimeter", "gramo por centímetro cúbico", "grama por centímetro cúbico"}, htAudioTerm{"grams per cubic centimeter", "gramos por centímetro cúbico", "gramas por centímetro cúbico"}, false},
	"kg/m³":  {htAudioTerm{"kilogram per cubic meter", "kilogramo por metro cúbico", "quilograma por metro cúbico"}, htAudioTerm{"kilograms per cubic meter", "kilogramos por metro cúbico", "quilogramas por metro cúbico"}, false},
	"m/s²":   {htAudioTerm{"meter per second squared", "metro por segundo al cuadrado", "metro por segundo ao quadrado"}, htAudioTerm{"meters per second squared", "metros por segundo al cuadrado", "metros por segundo ao quadrado"}, false},
	"g/mol":  {htAudioTerm{"gram per mole", "gramo por mol", "grama por mol"}, htAudioTerm{"grams per mole", "gramos por mol", "gramas por mol"}, false},
}

// htUnitAliases maps other spellings to the keys of htUnits.
var htUnitAliases = map[string]string{
	"μg": "µg", "mcg": "µg", "lbs": "lb", "mL": "ml", "\u2126": "\u03A9",
	"m2": "m²", "m3": "m³", "cm2": "cm²", "cm3": "cm³", "km2": "km²", "mm2": "mm²",
	"g/mL": "g/ml", "mg/mL": "mg/ml", "g/cm3": "g/cm³", "kg/m3": "kg/m³", "m/s2": "m/s²",
}

// htStandaloneUnits are read as words even without a number before them
// ("20 million km", "values in ml").
var htStandaloneUnits = []string{
	"µg", "μg", "mcg", "mg", "kg", "mL", "ml", "mm", "cm", "km", "km²", "m²", "m³", "cm²", "cm³", "mm²",
	"mmHg", "kHz", "MHz", "GHz", "kV", "kW", "MW", "kPa", "kWh", "km/h", "m/s",
}

var (
	htAmountUnitRegex     = regexp.MustCompile(`(` + htNotationAmount + `)(\s*)(` + htUnitAlternation(nil) + `)`)
	htStandaloneUnitRegex = regexp.MustCompile(htUnitAlternation(htStandaloneUnits))
)

// htUnitAlternation builds a regular expression alternation with the longest
// units first, so "km/h" is not read as "km".
func htUnitAlternation(units []string) string {
	if units == nil {
		for unit := range htUnits {
			units = append(units, unit)
		}
		for alias := range htUnitAliases {
			units = append(units, alias)
		}
	}
	units = append([]string(nil), units...)
	sort.Slice(units, func(i, j int) bool {
		if len(units[i]) != len(units[j]) {
			return len(units[i]) > len(units[j])
		}
		return units[i] < units[j]
	})
	for i := range units {
		units[i] = regexp.QuoteMeta(units[i])
	}
	return strings.Join(units, "|")
}

var htLegalLabels = htStringSet(`section sections paragraph paragraphs article articles item items chapter chapters
	parágrafo parágrafos artigo artigos inciso incisos capítulo capítulos capitulo capitulos seção seções
	párrafo párrafos artículo artículos sección secciones`)

var htChemicalElements = htStringSet(`H He Li Be B C N O F Ne Na Mg Al Si P S Cl Ar
	K Ca Sc Ti V Cr Mn Fe Co Ni Cu Zn Ga Ge As Se Br Kr
	Rb Sr Y Zr Nb Mo Tc Ru Rh Pd Ag Cd In Sn Sb Te I Xe
	Cs Ba La Ce Pr Nd Pm Sm Eu Gd Tb Dy Ho Er Tm Yb Lu
	Hf Ta W Re Os Ir Pt Au Hg Tl Pb Bi Po At Rn Fr Ra
	Ac Th Pa U Np Pu Am Cm Bk Cf Es Fm Md No Lr Rf Db
	Sg Bh Hs Mt Ds Rg Cn Nh Fl Mc Lv Ts Og`)

func htStringSet(words string) map[string]bool {
	ret := make(map[string]bool)
	for _, word := range strings.Fields(words) {
		ret[word] = true
	}
	return ret
}

var htMonths = map[string][]string{
	"en-US": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	"es-ES": {"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
	"pt-BR": {"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"},
}

// htReplaceWithContext replaces every match of re with the result of fn. Go
// regular expressions have no lookaround, so fn receives the text before and
// after the match, and returns false to keep the original text.
func htReplaceWithContext(text string, re *regexp.Regexp, fn func(groups []string, before string, after string) (string, bool)) string {
	matches := re.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}

	var builder strings.Builder
	last := 0
	for _, match := range matches {
		groups := make([]string, len(match)/2)
		for i := range groups {
			if match[2*i] >= 0 {
				groups[i] = text[match[2*i]:match[2*i+1]]
			}
		}
		replacement, ok := fn(groups, text[:match[0]], text[match[1]:])
		if !ok {
			continue
		}
		builder.WriteString(text[last:match[0]])
		builder.WriteString(replacement)
		last = match[1]
	}
	builder.WriteString(text[last:])
	return builder.String()
}

// htLastWord returns the letters at the end of the text.
func htLastWord(text string) string {
	index := strings.LastIndexFunc(text, func(r rune) bool { return !unicode.IsLetter(r) })
	if index < 0 {
		return text
	}
	_, size := utf8.DecodeRuneInString(text[index:])
	return text[index+size:]
}

func htIsWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

// htEndsWithWord and htStartsWithWord tell whether a match is glued to a word.
func htEndsWithWord(text string) bool {
	r, size := utf8.DecodeLastRuneInString(text)
	return size > 0 && htIsWordRune(r)
}

func htStartsWithWord(text string) bool {
	r, size := utf8.DecodeRuneInString(text)
	return size > 0 && htIsWordRune(r)
}

// htEndsInsideNumber reports whether the text ends in the middle of a number
// or of an identifier, e.g. before the "5" of "v2.5".
func htEndsInsideNumber(text string) bool {
	if htEndsWithWord(text) {
		return true
	}
	trimmed := strings.TrimRight(text, ".,")
	return trimmed != text && trimmed != "" && trimmed[len(trimmed)-1] >= '0' && trimmed[len(trimmed)-1] <= '9'
}

func htAmountIsOne(amount string) bool {
	whole, fraction, _ := strings.Cut(strings.ReplaceAll(amount, ",", "."), ".")
	return strings.TrimLeft(whole, "0") == "1" && strings.Trim(fraction, "0.") == "" && len(fraction) != 3
}

// htCountedAmount joins an amount and its noun. The digits are kept, because
// they are converted to words later, except when Spanish or Portuguese need a
// number that agrees with the noun ("un kilómetro", "duas libras").
func htCountedAmount(amount string, noun htCountedTerm, lang string) string {
	name := noun.many.text(lang)
	if htAmountIsOne(amount) {
		name = noun.one.text(lang)
	}
	return htAgreeingAmount(amount, noun.feminine, lang) + " " + name
}

func htAgreeingAmount(amount string, feminine bool, lang string) string {
	if lang != "es-ES" && lang != "pt-BR" {
		return amount
	}
	if _, fraction := htSplitArabicNumber(amount, lang); fraction != "" {
		return amount
	}

	plain := htArabicNumberTokenToWords(amount, lang)
	words := strings.Fields(plain)
	for i, word := range words {
		if !feminine {
			continue
		}
		switch word {
		case "um", "uno":
			words[i] = "una"
			if lang == "pt-BR" {
				words[i] = "uma"
			}
		case "dois":
			words[i] = "duas"
		case "veintiuno":
			words[i] = "veintiuna"
		default:
			if strings.HasSuffix(word, "entos") || strings.HasSuffix(word, "ientos") {
				words[i] = strings.TrimSuffix(word, "os") + "as"
			}
		}
	}
	agreed := strings.Join(words, " ")
	if !feminine && lang == "es-ES" {
		agreed = htArabicSpanishApocopate(agreed)
	}
	if agreed == plain {
		return amount
	}
	return agreed
}

// htNotationTokens keeps the technical tokens (addresses, paths, dates) that
// the other conversions must not change. Each token is replaced by a single
// private-use character.
type htNotationTokens struct {
	values []string
}

func (t *htNotationTokens) protect(value string) string {
	token := htTokenFirst + rune(len(t.values))
	if token > htTokenLast {
		return value
	}
	t.values = append(t.values, value)
	return string(token)
}

func (t *htNotationTokens) restore(text string) string {
	if len(t.values) == 0 {
		return text
	}
	var builder strings.Builder
	for _, r := range text {
		index := int(r - htTokenFirst)
		if r >= htTokenFirst && index < len(t.values) {
			builder.WriteString(t.values[index])
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

// htSpellTechnicalToken names the punctuation of an address or file path.
func htSpellTechnicalToken(token string, lang string) string {
	pieces := htURLPieceRegex.FindAllString(token, -1)
	for i, piece := range pieces {
		if term, ok := htPunctuationTerms[piece]; ok {
			pieces[i] = term.text(lang)
		}
	}
	return strings.Join(pieces, " ")
}

// htSplitSentencePunctuation separates the punctuation of the sentence from
// the end of a technical token.
func htSplitSentencePunctuation(token string) (string, string) {
	end := len(token)
	for end > 0 {
		last := token[end-1]
		if strings.IndexByte(".,;:!?", last) >= 0 {
			end--
			continue
		}
		closing := strings.IndexByte(")]}", last)
		if closing >= 0 && strings.Count(token[:end], string(last)) > strings.Count(token[:end], "([{"[closing:closing+1]) {
			end--
			continue
		}
		break
	}
	return token[:end], token[end:]
}

func htProtectTechnicalTokens(line string, lang string, tokens *htNotationTokens) string {
	spell := func(match string) string {
		core, suffix := htSplitSentencePunctuation(match)
		return tokens.protect(htSpellTechnicalToken(core, lang)) + suffix
	}
	if !strings.ContainsAny(line, "/@\\.") {
		return line
	}
	if strings.Contains(line, "://") || strings.Contains(line, "www.") {
		line = htURLRegex.ReplaceAllStringFunc(line, spell)
	}
	if strings.Contains(line, "@") {
		line = htEmailRegex.ReplaceAllStringFunc(line, spell)
	}
	line = htReplaceWithContext(line, htIPRegex, func(groups []string, before string, after string) (string, bool) {
		if htEndsInsideNumber(before) || (len(after) > 1 && after[0] == '.' && after[1] >= '0' && after[1] <= '9') {
			return "", false
		}
		// "1.270.999.990" is a number with thousands separators.
		octets := strings.Split(groups[0], ".")
		if len(octets[1]) == 3 && len(octets[2]) == 3 && len(octets[3]) == 3 {
			return "", false
		}
		for _, octet := range octets {
			if value, _ := strconv.Atoi(octet); value > 255 || (len(octet) > 1 && octet[0] == '0') {
				return "", false
			}
		}
		return spell(groups[0]), true
	})
	if strings.Contains(line, ":\\") {
		line = htWindowsPathRegex.ReplaceAllStringFunc(line, spell)
	}
	if !strings.Contains(line, "/") {
		return line
	}
	return htReplaceWithContext(line, htUnixPathRegex, func(groups []string, before string, _ string) (string, bool) {
		return spell(groups[0]), !htEndsWithWord(before) && !strings.HasSuffix(before, "~")
	})
}

// htConvertDates reads ISO dates in the language of the text. The order of day
// and month of other dates cannot be known, so they are only protected.
func htConvertDates(line string, lang string, tokens *htNotationTokens) string {
	line = htReplaceWithContext(line, htISODateRegex, func(groups []string, before string, after string) (string, bool) {
		if strings.HasSuffix(before, "-") || strings.HasPrefix(after, "-") {
			return "", false
		}
		date, err := time.Parse("2006-01-02", groups[0])
		if err != nil {
			return tokens.protect(groups[0]), true
		}
		lang := htArabicNumberLang(lang)
		month := htMonths[lang][int(date.Month())-1]
		day, year := strconv.Itoa(date.Day()), strconv.Itoa(date.Year())
		if lang == "en-US" {
			return month + " " + day + ", " + year, true
		}
		return day + " de " + month + " de " + year, true
	})
	return htLocalDateRegex.ReplaceAllStringFunc(line, tokens.protect)
}

func htConvertCurrencies(line string, lang string) string {
	if !strings.ContainsAny(line, "$€£¥₹₽₩₺¢") {
		return line
	}

	line = htReplaceWithContext(line, htAccountingRegex, func(groups []string, before string, _ string) (string, bool) {
		amount, symbol := groups[2], groups[1]
		if symbol == "" {
			amount, symbol = groups[3], groups[4]
		}
		// Accounting writes negative values between parentheses, but in prose
		// "(US$ 5)" after a word is only an explanation.
		if !strings.ContainsAny(amount, ".,") || strings.ContainsAny(strings.TrimSpace(before), ".") {
			return "", false
		}
		return htDomainTerm("minus", lang) + " " + htCountedAmount(amount, htCurrencies[symbol], lang), true
	})

	line = htReplaceWithContext(line, htCurrencyRangeRegex, func(groups []string, before string, _ string) (string, bool) {
		symbol := groups[3]
		if symbol == "" {
			symbol = groups[1]
		}
		if symbol == "" || htEndsInsideNumber(before) {
			return "", false
		}
		first := symbol
		if groups[1] != "" {
			first = groups[1]
		}
		return htCountedAmount(groups[2], htCurrencies[first], lang) + " " + htDomainTerm("to", lang) + " " +
			htCountedAmount(groups[4], htCurrencies[symbol], lang), true
	})

	line = htReplaceWithContext(line, htCurrencyPrefixRegex, func(groups []string, before string, _ string) (string, bool) {
		if htEndsWithWord(before) {
			return "", false
		}
		noun := htCurrencies[groups[1]]
		if scale := groups[3]; scale != "" {
			preposition := ""
			if scale != "mil" {
				preposition = htDomainTerm("of", lang)
			}
			return strings.Join(strings.Fields(groups[2]+" "+scale+" "+preposition+" "+noun.many.text(lang)), " "), true
		}
		return htCountedAmount(groups[2], noun, lang), true
	})

	return htReplaceWithContext(line, htCurrencySuffixRegex, func(groups []string, before string, _ string) (string, bool) {
		return htCountedAmount(groups[1], htCurrencies[groups[2]], lang), !htEndsInsideNumber(before)
	})
}

func htConvertCoordinates(line string, lang string) string {
	if !strings.ContainsAny(line, "°℃℉") {
		return line
	}
	line = htNegativeTemperatureRegex.ReplaceAllString(line, "${1}−${2}")
	line = strings.NewReplacer("℃", "°C", "℉", "°F").Replace(line)

	return htReplaceWithContext(line, htCoordinateRegex, func(groups []string, _ string, _ string) (string, bool) {
		direction := groups[2]
		switch direction {
		case "L":
			// Leste.
			if lang != "pt-BR" {
				return "", false
			}
			direction = "E"
		case "O", "NO", "SO":
			// Oeste.
			if lang != "pt-BR" && lang != "es-ES" {
				return "", false
			}
			direction = strings.Replace(direction, "O", "W", 1)
		}
		return groups[1] + " " + htDomainTerm("degrees", lang) + " " + htDomainTerm(direction, lang), true
	})
}

// htCanonicalRoman returns the value of a Roman numeral, or 0 when the text is
// not a valid one.
func htCanonicalRoman(text string) int {
	for _, r := range text {
		if _, ok := romanValues[r]; !ok {
			return 0
		}
	}
	value := htRomanToInt(text)
	canonical := ""
	rest := value
	for _, step := range []struct {
		value int
		text  string
	}{
		{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"}, {50, "L"},
		{40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
	} {
		for rest >= step.value {
			canonical += step.text
			rest -= step.value
		}
	}
	if canonical != text {
		return 0
	}
	return value
}

var htOrdinalOnes = map[string][]string{
	"es-ES": {"", "primero", "segundo", "tercero", "cuarto", "quinto", "sexto", "séptimo", "octavo", "noveno", "décimo",
		"undécimo", "duodécimo", "decimotercero", "decimocuarto", "decimoquinto", "decimosexto", "decimoséptimo", "decimoctavo", "decimonoveno"},
	"pt-BR": {"", "primeiro", "segundo", "terceiro", "quarto", "quinto", "sexto", "sétimo", "oitavo", "nono", "décimo"},
}

var htOrdinalTens = map[string][]string{
	"es-ES": {"", "décimo", "vigésimo", "trigésimo", "cuadragésimo", "quincuagésimo", "sexagésimo", "septuagésimo", "octogésimo", "nonagésimo"},
	"pt-BR": {"", "décimo", "vigésimo", "trigésimo", "quadragésimo", "quinquagésimo", "sexagésimo", "septuagésimo", "octogésimo", "nonagésimo"},
}

// htOrdinalToWords reads "16º" and "2ª". Values without a short name return
// only the number.
func htOrdinalToWords(digits string, feminine bool, lang string) string {
	lang = htArabicNumberLang(lang)
	if lang == "en-US" {
		return htEnglishOrdinalToWords(digits)
	}

	number, err := strconv.Atoi(digits)
	if err != nil || number < 1 || number > 99 {
		return digits
	}

	ones := htOrdinalOnes[lang]
	var words []string
	if number < len(ones) {
		words = []string{ones[number]}
	} else {
		words = []string{htOrdinalTens[lang][number/10]}
		if number%10 != 0 {
			words = append(words, ones[number%10])
		}
	}
	if feminine {
		for i := range words {
			words[i] = strings.TrimSuffix(words[i], "o") + "a"
		}
	}
	return strings.Join(words, " ")
}

func htConvertArticles(line string, lang string) string {
	return htReplaceWithContext(line, htArticleRegex, func(groups []string, _ string, after string) (string, bool) {
		if htStartsWithWord(after) {
			return "", false
		}
		return htDomainTerm("article", lang) + " " + groups[1], true
	})
}

func htConvertLegalSymbols(line string, lang string) string {
	if !strings.ContainsAny(line, "§¶") {
		return line
	}
	keys := map[string]string{"§": "section", "§§": "sections", "¶": "paragraph", "¶¶": "paragraphs"}
	return htReplaceWithContext(line, htLegalSymbolRegex, func(groups []string, _ string, after string) (string, bool) {
		return htDomainTerm(keys[groups[0]], lang) + htSpaceBefore(after), true
	})
}

func htConvertLegalNotation(line string, lang string) string {
	if strings.Contains(line, "rt.") {
		line = htConvertArticles(line, lang)
	}
	if lang != "en-US" && strings.Contains(line, "nc.") {
		line = htIncisoRegex.ReplaceAllString(line, htDomainTerm("inciso", lang)+" $1")
	}
	if lang == "pt-BR" && strings.Contains(line, "al.") {
		line = htReplaceWithContext(line, htAlineaRegex, func(groups []string, before string, _ string) (string, bool) {
			// "et al. e" is not a subitem.
			return htDomainTerm("alinea", lang) + " " + groups[1], !strings.HasSuffix(strings.TrimSpace(before), "et")
		})
	}
	line = htNumberAbbrRegex.ReplaceAllString(line, htDomainTerm("number", lang)+" $1")
	line = htReplaceWithContext(line, htPageRegex, func(groups []string, _ string, _ string) (string, bool) {
		if len(groups[1]) == 2 {
			return htDomainTerm("pages", lang) + " " + groups[2], true
		}
		return htDomainTerm("page", lang) + " " + groups[2], true
	})
	line = htConvertLegalSymbols(line, lang)
	line = htReplaceWithContext(line, htRomanValueRegex, func(groups []string, before string, _ string) (string, bool) {
		label := htLastWord(before)
		if !htLegalLabels[strings.ToLower(label)] {
			return "", false
		}
		// A lone C, D, L or M after a label is a letter ("Section C"), and "I"
		// after a lowercase English word is a pronoun ("the article I read").
		first, _ := utf8.DecodeRuneInString(label)
		if strings.Contains("C D L M", groups[1]) ||
			(groups[1] == "I" && htArabicNumberLang(lang) == "en-US" && unicode.IsLower(first)) {
			return "", false
		}
		value := htCanonicalRoman(groups[1])
		return " " + strconv.Itoa(value), value > 0
	})
	if !strings.ContainsAny(line, "ºª") {
		return line
	}
	return htReplaceWithContext(line, htOrdinalRegex, func(groups []string, before string, after string) (string, bool) {
		rest := strings.TrimLeft(after, " ")
		isTemperature := len(rest) > 0 && strings.IndexByte("CF", rest[0]) >= 0 && !htStartsWithWord(rest[1:])
		if htEndsInsideNumber(before) || htStartsWithWord(after) || isTemperature {
			return "", false
		}
		return htOrdinalToWords(groups[1], groups[2] == "ª", lang), true
	})
}

func htSpaceBefore(after string) string {
	if htStartsWithWord(after) {
		return " "
	}
	return ""
}

var htScriptDigits = strings.NewReplacer(
	"₀", "0", "₁", "1", "₂", "2", "₃", "3", "₄", "4", "₅", "5", "₆", "6", "₇", "7", "₈", "8", "₉", "9", "₊", "+", "₋", "−",
	"⁰", "0", "¹", "1", "²", "2", "³", "3", "⁴", "4", "⁵", "5", "⁶", "6", "⁷", "7", "⁸", "8", "⁹", "9", "⁺", "+", "⁻", "−", "ⁿ", "n")

// htConvertChemicalFormulas separates the elements and the counts of a formula
// ("C6H12O6" becomes "C 6 H 12 O 6"), so they are not read as a word. All the
// letters must be elements. A single element needs an unambiguous mark
// ("O₂", "Na⁺"), because "C1" and "B2" are usually codes.
func htConvertChemicalFormulas(line string, lang string) string {
	return htReplaceWithContext(line, htFormulaRegex, func(groups []string, before string, after string) (string, bool) {
		if htEndsWithWord(before) || htStartsWithWord(after) || strings.HasSuffix(before, "#") {
			return "", false
		}
		coefficient, formula, charge := groups[1], groups[2], groups[3]
		hasSubscript := strings.ContainsAny(formula, "₀₁₂₃₄₅₆₇₈₉")
		atoms := htAtomRegex.FindAllString(htScriptDigits.Replace(formula), -1)
		elements := 0
		for _, atom := range atoms {
			if atom[0] >= '0' && atom[0] <= '9' {
				continue
			}
			elements++
			if !htChemicalElements[atom] {
				return "", false
			}
		}
		if elements == len(atoms) && charge == "" {
			return "", false
		}
		if elements < 2 && !hasSubscript && charge == "" {
			return "", false
		}

		words := atoms
		if coefficient != "" {
			words = append([]string{coefficient}, words...)
		}
		if charge != "" {
			sign := htDomainTerm("plus", lang)
			if strings.HasSuffix(charge, "⁻") {
				sign = htDomainTerm("minus", lang)
			}
			if digits := htScriptDigits.Replace(strings.TrimRight(charge, "⁺⁻")); digits != "" {
				words = append(words, digits)
			}
			words = append(words, sign)
		}
		return strings.Join(words, " "), true
	})
}

// htConvertNumberRanges reads "1936–1939" as "1936 to 1939". A hyphen can also
// be a subtraction, a code or a phone number, so it is a range only when the
// numbers grow, are abbreviated ("1984-85") or are years before the common era.
func htConvertNumberRanges(line string, lang string) string {
	isExpression := strings.ContainsAny(line, htOperators)

	return htReplaceWithContext(line, htNumberChainRegex, func(groups []string, before string, after string) (string, bool) {
		left, percent, dash, right, chain := groups[1], groups[2], groups[3], groups[4], groups[5]
		if chain != "" || htEndsInsideNumber(before) || htStartsWithWord(after) && !unicode.IsLetter([]rune(after)[0]) {
			return "", false
		}
		if strings.HasSuffix(before, "-") || strings.HasSuffix(before, "/") || strings.HasPrefix(after, "-") || strings.HasPrefix(after, "/") {
			return "", false
		}

		lang := htArabicNumberLang(lang)
		leftWhole, leftFraction := htSplitArabicNumber(left, lang)
		rightWhole, rightFraction := htSplitArabicNumber(right, lang)
		if len(leftWhole) > 15 || len(rightWhole) > 15 {
			return "", false
		}
		leftValue, _ := strconv.ParseFloat(leftWhole+"."+leftFraction+"0", 64)
		rightValue, _ := strconv.ParseFloat(rightWhole+"."+rightFraction+"0", 64)
		grows := leftValue < rightValue
		isSpaced := strings.TrimSpace(dash) != dash
		isYear := len(leftWhole) >= 3 && len(rightWhole) >= 3

		if isExpression && !(isYear && grows && !isSpaced) {
			return "", false
		}
		if !grows {
			abbreviated := false
			if !isSpaced && len(rightWhole) == 2 && len(leftWhole) > 2 {
				abbreviated = leftWhole[len(leftWhole)-2:] < rightWhole
			}
			beforeEra := htBeforeEraRegex.MatchString(after)
			if !abbreviated && !beforeEra {
				return "", false
			}
		}
		return left + percent + " " + htDomainTerm("to", lang) + " " + right, true
	})
}

var htEraKeys = map[string]string{
	"BCE": "before_common_era", "BEC": "before_common_era", "AEC": "before_common_era",
	"CE": "common_era", "EC": "common_era",
	"BC": "before_christ", "AC": "before_christ",
	"AD": "after_christ", "DC": "after_christ",
}

var htEraLetters = strings.NewReplacer(".", "", " ", "", "\u00a0", "")

// htConvertEras reads "300 A.E.C." as "300 antes da era comum". It runs after
// the ranges, which use the era to recognize years that decrease.
func htConvertEras(line string, lang string) string {
	return htReplaceWithContext(line, htEraRegex, func(groups []string, _ string, after string) (string, bool) {
		if htStartsWithWord(after) {
			return "", false
		}
		era := htDomainTerm(htEraKeys[strings.ToUpper(htEraLetters.Replace(groups[2]))], lang)
		// The last dot of "A.E.C." can also finish the sentence.
		dot := groups[3]
		if dot != "" && strings.Contains(groups[2], ".") {
			next, _ := utf8.DecodeRuneInString(strings.TrimSpace(after))
			if strings.TrimSpace(after) != "" && !(after[0] == ' ' && unicode.IsUpper(next)) {
				dot = ""
			}
		}
		return groups[1] + " " + era + dot, true
	})
}

func htUnitTerm(unit string) htCountedTerm {
	if canonical, ok := htUnitAliases[unit]; ok {
		unit = canonical
	}
	return htUnits[unit]
}

func htConvertUnits(line string, lang string) string {
	for {
		// "120 cm x 80 cm": after the conversion there is no number before x.
		replaced := htDimensionRegex.ReplaceAllString(line, "$1 × $2")
		if replaced == line {
			break
		}
		line = replaced
	}

	line = htReplaceWithContext(line, htAmountUnitRegex, func(groups []string, before string, after string) (string, bool) {
		amount, space, unit := groups[1], groups[2], groups[3]
		next, size := utf8.DecodeRuneInString(after)
		if htEndsInsideNumber(before) || htStartsWithWord(after) || strings.ContainsRune("⁺⁻°º’'", next) && size > 0 {
			return "", false
		}
		if utf8.RuneCountInString(unit) == 1 {
			// "300 A.E.C.", "Structure 10L-26", "Figure 8h" and "5 L. H. Machi"
			// have no units.
			following := strings.TrimLeft(strings.TrimPrefix(after, "."), " ")
			initial, width := utf8.DecodeRuneInString(following)
			isAbbreviation := next == '.' && width > 0 && unicode.IsUpper(initial) &&
				(strings.HasPrefix(following[width:], ".") || !strings.HasPrefix(after, ". "))
			if isAbbreviation || next == '-' || next == '/' || htFigureLabelRegex.MatchString(before[max(0, len(before)-24):]) {
				return "", false
			}
			if unit == "s" && space == "" && !strings.ContainsAny(amount, ".,") {
				// "the number 1s" and "the 80s" are plurals.
				return "", false
			}
			if space == "" && unicode.IsUpper(rune(unit[0])) && strings.ContainsRune("AVWL", rune(unit[0])) && htStartsWithLabel(before) {
				return "", false
			}
		}
		return htCountedAmount(amount, htUnitTerm(unit), lang), true
	})

	return htReplaceWithContext(line, htStandaloneUnitRegex, func(groups []string, before string, after string) (string, bool) {
		if htEndsWithWord(before) || htStartsWithWord(after) || strings.HasSuffix(before, ".") || strings.HasSuffix(before, "/") || strings.HasPrefix(after, "/") {
			return "", false
		}
		return htUnitTerm(groups[0]).many.text(lang), true
	})
}

// htStartsWithLabel reports whether the last word before a code such as "10L"
// is a proper name ("Altar 4A"), not the verb or preposition of a measure.
func htStartsWithLabel(before string) bool {
	fields := strings.Fields(before[max(0, len(before)-60):])
	if len(fields) < 2 {
		return false
	}
	first, _ := utf8.DecodeRuneInString(fields[len(fields)-1])
	return unicode.IsUpper(first)
}

func htConvertMedicalNotation(line string, lang string) string {
	if !htMedicalAbbrRegex.MatchString(line) || !htMedicalContextRegex.MatchString(line) {
		return line
	}
	keys := map[string]string{
		"BID": "twice_daily", "TID": "thrice_daily", "QID": "four_times_daily", "PRN": "as_needed",
		"PO": "by_mouth", "IV": "intravenously", "IM": "intramuscularly", "Rx": "prescription",
	}
	hasMass := htMedicalMassRegex.MatchString(line)
	return htReplaceWithContext(line, htMedicalAbbrRegex, func(groups []string, _ string, _ string) (string, bool) {
		// "IV" is usually the number four. Read it as an administration route
		// only next to a measured dose.
		if !hasMass && (groups[1] == "IV" || groups[1] == "IM" || groups[1] == "PO") {
			return "", false
		}
		return htDomainTerm(keys[groups[1]], lang), true
	})
}

func htConvertScholarlyAbbreviations(line string, lang string) string {
	for _, item := range htScholarlyTerms {
		if strings.Contains(line, item.mark) {
			line = item.re.ReplaceAllString(line, item.term.text(lang))
		}
	}
	if strings.Contains(line, "d.") {
		line = htIdemRegex.ReplaceAllString(line, "${1}"+htDomainTerm("the_same", lang))
	}
	if strings.Contains(line, "ca.") {
		line = htApproximatelyRegex.ReplaceAllString(line, htDomainTerm("approximately", lang)+" $1")
	}
	if !strings.Contains(line, "etc.") {
		return line
	}
	return htReplaceWithContext(line, htEtceteraRegex, func(groups []string, _ string, after string) (string, bool) {
		// The dot of "etc." can also finish the sentence.
		if groups[1] != "" {
			return htDomainTerm("and_so_on", lang) + "." + groups[1], true
		}
		if strings.TrimSpace(after) == "" {
			return htDomainTerm("and_so_on", lang) + "." + after, true
		}
		return htDomainTerm("and_so_on", lang), true
	})
}

func htConvertEditorialSymbols(line string, lang string) string {
	if strings.ContainsAny(line, "•◦") {
		line = htBulletStartRegex.ReplaceAllString(line, "$1")
		line = htBulletRegex.ReplaceAllString(line, ", ")
	}
	if strings.Contains(line, "·") && !strings.ContainsAny(line, htOperators) {
		line = htMiddleDotRegex.ReplaceAllString(line, "$1, $2")
	}

	if strings.ContainsAny(line, "#@+") {
		line = htReplaceWithContext(line, htCodeNameRegex, func(groups []string, _ string, after string) (string, bool) {
			if htStartsWithWord(after) {
				return "", false
			}
			if groups[1] == "C++" {
				return "C " + htDomainTerm("plus_sign", lang) + " " + htDomainTerm("plus_sign", lang), true
			}
			return groups[1][:1] + " " + htDomainTerm("sharp", lang), true
		})
		line = htHashNumberRegex.ReplaceAllString(line, "${1}"+htDomainTerm("number", lang)+" $2")
		line = htHashtagRegex.ReplaceAllString(line, "${1}"+htDomainTerm("hashtag", lang)+" $2")
		line = htHandleRegex.ReplaceAllString(line, "${1}"+htDomainTerm("at", lang)+" $2")
	}
	if strings.Contains(line, "&") {
		line = htAmpersandRegex.ReplaceAllString(line, "${1}"+htDomainTerm("and", lang)+"$2")
	}
	if !strings.ContainsFunc(line, func(r rune) bool { _, ok := htEditorialSymbols[r]; return r >= 0x80 && ok }) {
		return line
	}

	var builder strings.Builder
	for i, r := range line {
		term, ok := htEditorialSymbols[r]
		if !ok {
			builder.WriteRune(r)
			continue
		}
		after := line[i+utf8.RuneLen(r):]
		if r == '©' && (after == "" || strings.IndexByte(",.:;)?!", after[0]) >= 0) && !strings.HasSuffix(line[:i], "(") {
			// Markdown turns "(C)", e.g. the Roman numeral, into this sign. A
			// copyright sign always has an owner or a year after it.
			builder.WriteString("(C)")
			continue
		}
		if htEndsWithWord(line[:i]) {
			builder.WriteByte(' ')
		}
		builder.WriteString(term.text(lang))
		builder.WriteString(htSpaceBefore(after))
	}
	return htSpacesRegex.ReplaceAllString(builder.String(), " ")
}

// htConvertBits reads "bps" as basis points or as bits per second.
func htConvertBits(line string, lang string) string {
	key := "bits_second"
	if htFinanceContextRegex.MatchString(line) {
		key = "basis_points"
	} else if !htNetworkContextRegex.MatchString(line) {
		return line
	}
	return htBasisPointsRegex.ReplaceAllString(line, "$1 "+htDomainTerm(key, lang))
}

// htConvertNotationLine applies all conversions to one line, so a conversion
// never joins two paragraphs or table rows.
func htConvertNotationLine(line string, lang string) string {
	if strings.TrimSpace(line) == "" {
		return line
	}

	var tokens htNotationTokens
	line = htProtectTechnicalTokens(line, lang, &tokens)
	line = htConvertDates(line, lang, &tokens)
	line = htConvertCurrencies(line, lang)
	line = htConvertCoordinates(line, lang)
	line = htConvertLegalNotation(line, lang)
	if strings.ContainsAny(line, "0123456789₀₁₂₃₄₅₆₇₈₉⁺⁻") {
		line = htConvertChemicalFormulas(line, lang)
		line = htConvertNumberRanges(line, lang)
	}
	line = htConvertEras(line, lang)
	// Medical abbreviations need the units to recognize a dose.
	line = htConvertMedicalNotation(line, lang)
	if strings.Contains(line, "bps") {
		line = htConvertBits(line, lang)
	}
	line = htConvertUnits(line, lang)
	line = htConvertScholarlyAbbreviations(line, lang)
	line = htConvertEditorialSymbols(line, lang)
	line = htConvertMathNotation(line, lang)
	return tokens.restore(line)
}

// htConvertNotation converts the notation of a text without markup. It must
// run before the Greek letters and the mathematical symbols become words.
func htConvertNotation(text string, lang string) string {
	// Known sites are announced by name instead of being spelled.
	text = htReplaceSocialMediaUrls(text)

	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = htConvertNotationLine(lines[i], lang)
	}
	return strings.Join(lines, "\n")
}

// htConvertPercentages runs after the arithmetic conversions, which need the
// "%" next to its number.
func htConvertPercentages(text string, lang string) string {
	return htReplaceWithContext(text, htPercentRegex, func(groups []string, _ string, after string) (string, bool) {
		return groups[1] + " " + htDomainTerm("percent", lang) + htSpaceBefore(after), true
	})
}
