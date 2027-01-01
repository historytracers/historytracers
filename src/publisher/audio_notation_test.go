// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"
	"testing"

	. "github.com/historytracers/common"
)

type notationCase struct {
	lang string
	in   string
	want string
}

func checkNotation(t *testing.T, cases []notationCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.lang+"/"+tc.in, func(t *testing.T) {
			got := htConvertNotation(tc.in, tc.lang)
			if got != tc.want {
				t.Errorf("got  %q\nwant %q", got, tc.want)
			}
			// The pipeline converts some texts twice.
			if again := htConvertNotation(got, tc.lang); again != got {
				t.Errorf("second conversion changed the text: %q", again)
			}
		})
	}
}

// htAudioOf runs the whole audio pipeline of a class text.
func htAudioOf(t *testing.T, text string, lang string) string {
	t.Helper()
	htLoadKeywordFile("common_keywords", lang)
	htLoadKeywordFile("math_keywords", lang)
	txt := HTText{Text: text, Format: "html"}
	return strings.TrimSpace(htAdjustAudioStringBeforeWrite(htTextToHumanText(&txt, lang, false), lang))
}

func TestHTNotationLegal(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "§ 5, §§ 6–8, ¶ 2", "section 5, sections 6 to 8, paragraph 2"},
		{"en-US", "See Art. 5, Article II, No. 7, p. 42 and pp. 42–43", "See article 5, Article 2, number 7, page 42 and pages 42 to 43"},
		{"pt-BR", "o Art. 5º, § 1º, inc. II, al. b e nº 7", "o artigo quinto, parágrafo primeiro, inciso 2, alínea b e número 7"},
		{"es-ES", "el art. 5.º, § 1.º y n.º 7", "el artículo quinto, párrafo primero y número 7"},
		{"pt-BR", "o 16º rei e a 23ª rainha", "o décimo sexto rei e a vigésima terceira rainha"},
		{"es-ES", "el 13.º rey", "el decimotercero rey"},
		// Not legal notation.
		{"pt-BR", "Redondo et al. e outros", "Redondo et al. e outros"},
		{"en-US", "the article I read, Section C", "the article I read, Section C"},
		{"pt-BR", "Mateus Leme, cap. 3", "Mateus Leme, cap. 3"},
		{"pt-BR", "104 ºF", "104 ºF"},
	})
}

func TestHTNotationChemistry(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "C6H12O6, H₂O, CO2 and O₂", "C 6 H 12 O 6, H 2 O, C O 2 and O 2"},
		{"en-US", "2H₂ + O₂ and Ca(OH)₂", "2 H 2 + O 2 and Ca O H 2"},
		{"pt-BR", "Na⁺, Ca²⁺ e Cl⁻", "Na mais, Ca 2 mais e Cl menos"},
		{"en-US", "COVID19, B2, CpM13 and M269", "COVID19, B2, CpM13 and M269"},
	})
}

func TestHTNotationCurrencies(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "$1, €2, £3, ¥4, US$6 and R$7", "1 dollar, 2 euros, 3 pounds, 4 yen, 6 US dollars and 7 Brazilian reals"},
		{"en-US", "from $5-$10, and $5 million", "from 5 dollars to 10 dollars, and 5 million dollars"},
		{"en-US", "balance ($1,234.50)", "balance minus 1,234.50 dollars"},
		{"pt-BR", "US$ 1, £ 2 e R$ 5 milhões", "1 dólar americano, duas libras e 5 milhões de reais"},
		{"es-ES", "1 € y 200 £", "un euro y doscientas libras"},
	})
}

func TestHTNotationUnits(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "1 µg in 10 mL at 80 km/h over 12 m²", "1 microgram in 10 milliliters at 80 kilometers per hour over 12 square meters"},
		{"en-US", "20 million square km and 10 μg", "20 million square kilometers and 10 micrograms"},
		{"en-US", "51.5° N, 180°E", "51.5 degrees north, 180 degrees east"},
		{"pt-BR", "180° O e 30° L", "180 graus oeste e 30 graus leste"},
		{"es-ES", "1 km y 21 kg", "un kilómetro y veintiún kilogramos"},
		{"pt-BR", "24h e 2 h", "24 horas e duas horas"},
		{"en-US", "120 cm x 80 cm", "120 centimeters × 80 centimeters"},
		{"en-US", "a rate of 25 bps", "a rate of 25 basis points"},
		{"en-US", "a network of 10 bps", "a network of 10 bits per second"},
		// Codes, initials and eras are not units.
		{"en-US", "Structure 10L-26 and Figure 8h", "Structure 10L-26 and Figure 8h"},
		{"en-US", "the number 1s", "the number 1s"},
	})
}

func TestHTNotationRangesAndDates(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "1936–1939, 1984-85 and 1%-4%", "1936 to 1939, 1984 to 85 and 1% to 4%"},
		{"en-US", "1800 - 1650 BCE", "1800 to 1650 before the common era"},
		{"pt-BR", "Páginas 6–8", "Páginas 6 a 8"},
		{"en-US", "on 2026-01-02", "on January 2, 2026"},
		{"pt-BR", "em 2026-01-02", "em 2 de janeiro de 2026"},
		// Subtractions, codes and invalid dates.
		{"en-US", "5-3 = 2", "5-3 = 2"},
		{"en-US", "1000 - 175", "1000 - 175"},
		{"en-US", "3 - 5 = x", "3 - 5 = x"},
		{"en-US", "ISBN 978-0-19-953", "ISBN 978-0-19-953"},
		{"en-US", "2026-02-30 and 31/12/2026", "2026-02-30 and 31/12/2026"},
	})
}

func TestHTNotationEras(t *testing.T) {
	checkNotation(t, []notationCase{
		{"pt-BR", "por volta de 300 A.E.C.", "por volta de 300 antes da era comum."},
		{"pt-BR", "Em 300 A.E.C. o rei (240 A.E.C.). Depois", "Em 300 antes da era comum o rei (240 antes da era comum). Depois"},
		{"es-ES", "en 300 A.E.C. El rey, siglo V a.C., 20 d. C. y siglo II E.C.", "en 300 antes de la era común. El rey, siglo V antes de Cristo, 20 después de Cristo y siglo II de la era común."},
		{"en-US", "500 B.E.C. and the fourth millennium BCE, 44 BC, 500 CE.", "500 before the common era and the fourth millennium before the common era, 44 before Christ, 500 of the common era."},
		// Explanations of the letters and places are not dates.
		{"pt-BR", "A sigla A.E.C. (Antes da Era Comum)", "A sigla A.E.C. (Antes da Era Comum)"},
		{"en-US", "in Washington, D.C. The treaty", "in Washington, D.C. The treaty"},
	})
}

func TestHTNotationEditorial(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "See e.g. Smith vs. Jones, i.e. both, cf. ca. 500", "See for example Smith versus Jones, that is both, compare approximately 500"},
		{"en-US", "pots, etc. The king (pots, etc.) left", "pots, and so on. The king (pots, and so on) left"},
		{"en-US", "©ESA and Tom & Jerry™", "copyright ESA and Tom and Jerry trademark"},
		{"en-US", "one hundred ©, which", "one hundred (C), which"},
		{"en-US", "• One · Two", "One, Two"},
		{"en-US", "#5, #science, @ana, C++ and C#", "number 5, hashtag science, at ana, C plus sign plus sign and C sharp"},
		{"en-US", "⚠ Contradictions", "⚠ Contradictions"},
	})
}

func TestHTNotationMedicine(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "Take 250 mg BID", "Take 250 milligrams twice a day"},
		{"pt-BR", "Tome 250 mg IV", "Tome 250 miligramas por via intravenosa"},
		{"en-US", "a dose in Book IV", "a dose in Book IV"},
	})
}

func TestHTNotationTechnicalTokens(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "(https://example-site.com/a_b?x=1).", "(https colon slash slash example hyphen site dot com slash a underscore b question mark x equals sign 1)."},
		{"pt-BR", "ana@example.com", "ana arroba example ponto com"},
		{"en-US", "Ping 192.168.0.1", "Ping 192 dot 168 dot 0 dot 1"},
		{"en-US", "1.270.999.990", "1.270.999.990"},
	})
	if got := htConvertNotation("https://www.youtube.com/watch?v=a", "en-US"); got != "You Tube" {
		t.Errorf("social address = %q", got)
	}
}

func TestHTNotationMathematics(t *testing.T) {
	checkNotation(t, []notationCase{
		{"en-US", "dy/dx, d²y/dx² and ∂f/∂x", "derivative of y with respect to x, derivative of order 2 of y with respect to x and partial derivative of f with respect to x"},
		{"pt-BR", "∂²f/∂x∂y", "derivada parcial de ordem 2 de f em relação a x e y"},
		{"en-US", "∑_{i=1}^n i", "summation from i=1 to n of i"},
		{"en-US", "lim_{x→0} f(x)", "limit as x tends to 0 of f(x)"},
		{"en-US", "f'(x) and f″(x)", "derivative of f(x) and derivative of order 2 of f(x)"},
		{"en-US", "5! = 120 and n!", "5 factorial = 120 and n factorial"},
		{"en-US", "x₁ and a_n", "x subscript 1 and a subscript n"},
		{"en-US", "10¹² and 10⁻³", "10 to the power of 12 and 10 to the power of minus 3"},
		{"en-US", "∇²f, ∇·F, ∇×F and ∇f", "Laplacian of f, divergence of F, curl of F and gradient of f"},
		{"en-US", "⌊x⌋ and ⌈x⌉", "floor of (x) and ceiling of (x)"},
		{"en-US", "1/2 + 1/4", "1 ÷ 2 + 1 ÷ 4"},
		// Prose.
		{"en-US", "they add up to 9!", "they add up to 9!"},
		{"pt-BR", "o rei do/da", "o rei do/da"},
		{"en-US", "The theory (1/2)", "The theory (1/2)"},
		{"en-US", "the king's crown, point A′", "the king's crown, point A′"},
	})
}

func TestHTMathMLStructures(t *testing.T) {
	cases := []struct {
		name string
		lang string
		in   string
		want string
	}{
		{"limits", "en-US", "<munderover><mo>∑</mo><mrow><mi>n</mi><mo>=</mo><mn>1</mn></mrow><mn>10</mn></munderover><mi>n</mi>", "summation from n = 1 to 10 of n"},
		{"limit", "pt-BR", "<munder><mo>lim</mo><mrow><mi>x</mi><mo>→</mo><mn>0</mn></mrow></munder><mi>x</mi>", "limite quando x tende a 0 de x"},
		{"roots", "es-ES", "<msqrt><mi>x</mi><mo>+</mo><mn>1</mn></msqrt><mo>=</mo><mroot><mi>x</mi><mn>5</mn></mroot>", "raíz cuadrada de (x + 1) = raíz de orden 5 de x"},
		{"subscript", "en-US", "<msub><mi>x</mi><mn>1</mn></msub>", "x subscript 1"},
		{"indented power", "en-US", "<msup>\n <mi>x</mi>\n <mn>2</mn>\n</msup>", "x squared"},
		{"expression in exponent", "en-US", "<msup><mi>x</mi><mrow><mi>n</mi><mo>+</mo><mn>1</mn></mrow></msup>", "x to the power of (n + 1)"},
		{"fraction in power", "en-US", "<msup><mrow><mo>(</mo><mfrac><mn>1</mn><mn>2</mn></mfrac><mo>)</mo></mrow><mn>2</mn></msup>", "( 1 divided by 2 ) squared"},
		{"derivative", "en-US", "<mfrac><mrow><mi>d</mi><mi>y</mi></mrow><mrow><mi>d</mi><mi>x</mi></mrow></mfrac>", "derivative of y with respect to x"},
		{"vector", "pt-BR", "<mover><mi>v</mi><mo>→</mo></mover>", "vetor v"},
		{"factorial", "en-US", "<mi>n</mi><mo>!</mo>", "n factorial"},
		{"absolute value", "en-US", `<mfenced open="|" close="|"><mi>x</mi></mfenced>`, "absolute value of (x)"},
		{"matrix", "en-US", "<mtable><mtr><mtd><mn>1</mn></mtd><mtd><mn>2</mn></mtd></mtr></mtable>", "matrix, row 1, column 1, 1, column 2, 2, end matrix"},
		{"annotation", "en-US", "<semantics><mi>x</mi><annotation>\\x</annotation></semantics>", "x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			old := mathKeywords
			mathKeywords = make([]string, 37)
			mathKeywords[36] = "divided by"
			t.Cleanup(func() { mathKeywords = old })

			got, err := htHTML2Text("<p><math>"+tc.in+"</math></p>", tc.lang)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got  %q\nwant %q", got, tc.want)
			}
		})
	}

	got, err := htHTML2Text(`<math aria-label="the golden ratio"><mi>φ</mi></math>`, "en-US")
	if err != nil || got != "the golden ratio" {
		t.Errorf("described expression = %q, %v", got, err)
	}
}

func TestHTNotationPipeline(t *testing.T) {
	useRepoSource(t)

	checks := []notationCase{
		{"en-US", "<p>E = mc<sup>2</sup></p>", "E equals mc squared."},
		{"en-US", "<p>c<sup>2</sup> - b<sup>2</sup></p>", "c squared minus b squared."},
		{"en-US", "<p>H<sub>2</sub>O and CO<sub>2</sub> gas</p>", "H two O and C O two gas."},
		{"en-US", "<p>Africa <sup>[1][2]</sup></p>", "Africa footnote one, footnote two."},
		{"pt-BR", "<p>12 km<sup>2</sup>, 45% e 2 libras</p>", "doze quilômetros quadrados, quarenta e cinco por cento e dois libras."},
		{"en-US", "<p>the 21<sup>st</sup> day</p>", "the twenty first day."},
		{"en-US", "<p>biblos (βίβλος), sigma (Σ) and 2πr</p>", "biblos, sigma and two pi r."},
		// A letter can name a section of a text; other Roman numerals are numbers.
		{"en-US", "<p>Read Section C, Section D and Section IV</p>", "Read Section C, Section D and Section four."},
		{"es-ES", "<p>Lea la Sección C, la sección L y la Sección IV</p>", "Lea la Sección C, la sección L y la Sección cuatro."},
		{"pt-BR", "<p>Leia a Seção C, a seção M e a Seção IV</p>", "Leia a Seção C, a seção M e a Seção quatro."},
		{"en-US", "<p>natural numbers (ℕ), x ∈ ℝ</p>", "natural numbers, x belongs to real numbers."},
		{"es-ES", "<p>5 μg de NaCl a −10 °C</p>", "cinco microgramos de NaCl a menos diez grados celsius."},
		{"en-US", `<p>Mail <a href="mailto:a@b.org">a@b.org</a></p>`, "Mail a at b dot org."},
	}
	for _, tc := range checks {
		t.Run(tc.lang+"/"+tc.in, func(t *testing.T) {
			if got := htAudioOf(t, tc.in, tc.lang); got != tc.want {
				t.Errorf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestHTIntegralSentences(t *testing.T) {
	useRepoSource(t)

	checks := []notationCase{
		{"en-US", "∫ x² dx", "the integral of x squared with respect to x."},
		{"en-US", "∫_a^b f(x) dx = F(b) − F(a)", "the integral from a to b of f of x with respect to x equals F of b minus F of a."},
		{"pt-BR", "∫₀¹ x² dx", "a integral de zero até um de x ao quadrado em relação a x."},
		{"es-ES", "∫_0^π sin(x) dx = 2", "la integral desde cero hasta pi de seno de x con respecto a x igual dos."},
		{"en-US", "∫_{-∞}^{∞} e^{-x²} dx", "the integral from minus infinity to infinity of e to the power of minus x squared with respect to x."},
		{"en-US", "∫_0^π/2 cos θ dθ", "the integral from zero to pi divided by two of cosine of theta with respect to theta."},
		{"en-US", "∫_0^3 2x sin(x) dx", "the integral from zero to three of two x sine of x with respect to x."},
		{"en-US", "∫ dx/x", "the integral of one divided by x with respect to x."},
		{"en-US", "∫ (x-1)/(x²+1) dx", "the integral of (x minus one) divided by (x squared plus one) with respect to x."},
		{"en-US", "∫ dy/dx dx", "the integral of derivative of y with respect to x with respect to x."},
		{"en-US", "∬_D f(x,y) dA", "the double integral over D of f of x and y with respect to the area."},
		{"pt-BR", "∬ f(x,y) dx dy", "a integral dupla de f de x e y em relação às variáveis x e y."},
		{"es-ES", "∭_V ρ dV", "la integral triple sobre V de rho con respecto al volumen."},
		{"en-US", "∮_C F · dr", "the contour integral along C of F in scalar product with the differential of r."},
		{"en-US", "∮_C P dx + Q dy", "the contour integral along C of P with respect to x plus Q with respect to y."},
		{"pt-BR", "∫_0^1∫_0^2 y dx dy", "a integral de zero até um da integral de zero até dois de y em relação a x, em relação a y."},
		{"en-US", "∫_0^1 x dx + ∫_1^2 x dx", "the integral from zero to one of x with respect to x plus the integral from one to two of x with respect to x."},
		{"en-US", "∫_ℝ f(x) dx", "the integral over real numbers of f of x with respect to x."},
		{"en-US", "∫<sub>0</sub><sup>1</sup> x<sup>2</sup> dx", "the integral from zero to one of x squared with respect to x."},
		// The integral belongs to the sentence around it.
		{"en-US", "The area is ∫_0^2 x dx, and it is 2.", "The area is the integral from zero to two of x with respect to x, and it is two."},
		{"en-US", "The integral ∫_0^1 x dx is small", "The integral from zero to one of x with respect to x is small."},
		{"pt-BR", "O valor de ∫ x dx", "O valor da integral de x em relação a x."},
		{"en-US", "The sign ∫ was created by Leibniz", "The sign integral was created by Leibniz."},
		// MathML.
		{"en-US", "<math><msubsup><mo>∫</mo><mn>0</mn><mn>1</mn></msubsup><msup><mi>x</mi><mn>2</mn></msup><mi>d</mi><mi>x</mi></math>", "the integral from zero to one of x squared with respect to x."},
		{"en-US", "<math><munderover><mo>∫</mo><mn>1</mn><mi>∞</mi></munderover><mfrac><mrow><mi>d</mi><mi>x</mi></mrow><mi>x</mi></mfrac></math>", "the integral from one to infinity of one divided by x with respect to x."},
		{"pt-BR", "<math><msub><mo>∮</mo><mi>C</mi></msub><mi>F</mi><mo>·</mo><mi>d</mi><mi>r</mi></math>", "a integral de contorno ao longo de C de F em produto escalar com o diferencial de r."},
	}
	for _, tc := range checks {
		t.Run(tc.lang+"/"+tc.in, func(t *testing.T) {
			got := strings.ReplaceAll(htAudioOf(t, "<p>"+tc.in+"</p>", tc.lang), "\u00a0", "~")
			if got != tc.want {
				t.Errorf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}
