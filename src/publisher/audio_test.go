// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"

	. "github.com/historytracers/common"
)

func TestHTReplaceMultiplication(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "portuguese word xadrez", in: "o xadrez e a matemática", want: "o xadrez e a matemática"},
		{name: "portuguese word aux", in: "L’Anse aux Meadows", want: "L’Anse aux Meadows"},
		{name: "axis label", in: "eixo x", want: "eixo x"},
		{name: "name with x", in: "Yax Pasaj Chan Yopaat", want: "Yax Pasaj Chan Yopaat"},
		{name: "letter list", in: "w, x, y, z", want: "w, x, y, z"},
		{name: "numbers", in: "25 x 25", want: "25 vezes 25"},
		{name: "variables", in: "a x N", want: "a vezes N"},
		{name: "fraction", in: "3×1/2", want: "3 vezes 1/2"},
		{name: "parentheses", in: "(a x b)", want: "(a vezes b)"},
		{name: "mixed operands", in: "2 x (3 + 4)", want: "2 vezes (3 + 4)"},
		{name: "function", in: "c × cos (θ)", want: "c vezes cos (θ)"},
		{name: "chained x", in: "2 x 3 x 4", want: "2 vezes 3 vezes 4"},
		{name: "chained sign", in: "2 × 3 × 4", want: "2 vezes 3 vezes 4"},
		{name: "word operands", in: "Total Fruits × Fingers", want: "Total Fruits vezes Fingers"},
		{name: "prose sign with comma", in: "o sinal de multiplicação ×, que lemos", want: "o sinal de multiplicação ×, que lemos"},
		{name: "heading sign", in: "Um novo sinal: × (vezes)", want: "Um novo sinal: × (vezes)"},
		{name: "word containing x before sign", in: "box x 3", want: "box x 3"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := htReplaceMultiplication(tc.in, " vezes "); got != tc.want {
				t.Errorf("htReplaceMultiplication(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHTReplaceSubtraction(t *testing.T) {
	cases := []struct {
		name string
		lang string
		in   string
		want string
	}{
		{name: "ascii hyphen in equation", lang: "en-US", in: "9 - 1 = 8", want: "9 minus 1 = 8"},
		{name: "unicode minus in equation", lang: "en-US", in: "9 − 1 = 8", want: "9 minus 1 = 8"},
		{name: "unicode minus in prose expression", lang: "en-US", in: "the subtraction of 1000 − 175?", want: "the subtraction of 1000 minus 175?"},
		{name: "word operands in equation", lang: "en-US", in: "Protons in Tritium − Protons in Hydrogen = 1 − 1 = 0", want: "Protons in Tritium minus Protons in Hydrogen = 1 minus 1 = 0"},
		{name: "standalone equation before another equation line", lang: "en-US", in: "1000 - 175.\n\n900 + 100 - 175.", want: "1000 minus 175.\n\n900 + 100 minus 175."},
		{name: "hyphenated range", lang: "en-US", in: "581 - 618.", want: "581 - 618."},
		{name: "numeric range with words", lang: "en-US", in: "91 - 100 Metate simétrico.", want: "91 - 100 Metate simétrico."},
		{name: "minus sign in prose", lang: "en-US", in: "The minus sign (−) tells us the direction.", want: "The minus sign (−) tells us the direction."},
		{name: "button label", lang: "en-US", in: "Use plus and − to change the value.", want: "Use plus and − to change the value."},
		{name: "negative number", lang: "en-US", in: "-1 = -1", want: "-1 = -1"},
		{name: "portuguese", lang: "pt-BR", in: "9 - 1 = 8", want: "9 menos 1 = 8"},
		{name: "spanish", lang: "es-ES", in: "9 - 1 = 8", want: "9 menos 1 = 8"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := htReplaceSubtraction(tc.in, tc.lang); got != tc.want {
				t.Errorf("htReplaceSubtraction(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTReplaceMathSubtraction(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "9 - 1 = 8", want: "9 minus 1 equals 8"},
		{lang: "es-ES", in: "9 - 1 = 8", want: "9 menos 1 igual 8"},
		{lang: "pt-BR", in: "9 - 1 = 8", want: "9 menos 1 igual 8"},
		{lang: "en-US", in: "581 - 618.", want: "581 - 618."},
	}

	for _, tc := range cases {
		t.Run(tc.lang+"/"+tc.in, func(t *testing.T) {
			if got := htReplaceMath(tc.in, tc.lang); got != tc.want {
				t.Errorf("htReplaceMath(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTReplaceMathUsesLocalizedKeywords(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "2 x 3 + 1 = 7", want: "2 times 3 plus 1 equals 7"},
		{lang: "es-ES", in: "2 x 3 + 1 = 7", want: "2 veces 3 más 1 igual 7"},
		{lang: "pt-BR", in: "2 x 3 + 1 = 7", want: "2 vezes 3 mais 1 igual 7"},
		{lang: "en-US", in: "20 ÷ 4 = 5", want: "20 divided by 4 equals 5"},
		{lang: "es-ES", in: "20 ÷ 4 = 5", want: "20 dividido por 4 igual 5"},
		{lang: "pt-BR", in: "20 ÷ 4 = 5", want: "20 dividido por 4 igual 5"},
		{lang: "pt-BR", in: "Sun Tzu, o xadrez e a matemática", want: "Sun Tzu, o xadrez e a matemática"},
	}

	for _, tc := range cases {
		t.Run(tc.lang+"/"+tc.in, func(t *testing.T) {
			if got := htReplaceMath(tc.in, tc.lang); got != tc.want {
				t.Errorf("htReplaceMath(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTReplaceMathSymbols(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		name string
		lang string
		in   string
		want string
	}{
		{
			name: "union en-US",
			lang: "en-US",
			in:   "H = A ∪ M ∪ O ∪ E ∪ C ∪ I ∪ h",
			want: "H equals A union M union O union E union C union I union h",
		},
		{
			name: "union es-ES",
			lang: "es-ES",
			in:   "H = A ∪ M ∪ O ∪ E ∪ C ∪ I ∪ h",
			want: "H igual A unión M unión O unión E unión C unión I unión h",
		},
		{
			name: "union pt-BR",
			lang: "pt-BR",
			in:   "H = A ∪ M ∪ O ∪ E ∪ C ∪ I ∪ h",
			want: "H igual A união M união O união E união C união I união h",
		},
		{
			name: "set and logic symbols",
			lang: "en-US",
			in:   "x ∈ A ∩ B, y ∉ C, A ⊆ B, A ⊂ B, A ⊇ B, A ⊃ B, A ∖ B, A = ∅",
			want: "x belongs to A intersection B, y does not belong to C, A subset of or equal to B, A subset of B, A superset of or equal to B, A superset of B, A set difference B, A equals empty set",
		},
		{
			name: "comparisons and arithmetic",
			lang: "en-US",
			in:   "a ≤ b ≥ c ≠ d ≈ e ≪ f ≫ g ± h < i > j",
			want: "a less than or equal to b greater than or equal to c not equal to d approximately equal to e much less than f much greater than g plus or minus h less than i greater than j",
		},
		{
			name: "calculus and miscellaneous",
			lang: "en-US",
			in:   "r = √25 ≈ 7.1; ∑ n; ∞; ∝; ∠; ⊥; ∥; ∴; ∵; ∫; ∂; ∇",
			want: "r equals square root of 25 approximately equal to 7.1; summation n; infinity; proportional to; angle; perpendicular; parallel to; therefore; because; integral; partial derivative; gradient",
		},
		{
			name: "arrows and implication",
			lang: "en-US",
			in:   "Menu → Options ⇔ A ⇒ B",
			want: "Menu right arrow Options if and only if A implies B",
		},
		{
			name: "ascii sequences",
			lang: "en-US",
			in:   "a <= b, c >= d, e != f, g -> h",
			want: "a less than or equal to b, c greater than or equal to d, e not equal to f, g right arrow h",
		},
		{
			name: "localized union in expression",
			lang: "pt-BR",
			in:   "A ∪ B",
			want: "A união B",
		},
		{
			name: "localized intersection in expression",
			lang: "es-ES",
			in:   "A ∩ B",
			want: "A intersección B",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := htReplaceMath(tc.in, tc.lang)
			if got != tc.want {
				t.Errorf("htReplaceMath(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTReplaceMathSymbolsRemovesAllMathSymbols(t *testing.T) {
	useRepoSource(t)

	in := "∪∩∈∉⊆⊂⊇⊃∅∖≈≫≪±∞∝√⊕⇔∑→≥≤≠⇒∀∃∧∨¬∫∂∇⋃⋂∔∸⨯⊏"
	for _, lang := range htLangPaths {
		got := htReplaceMath(in, lang)
		for _, r := range got {
			if unicode.Is(unicode.Sm, r) {
				t.Errorf("%s: math symbol %q remained in %q", lang, r, got)
			}
		}
		if strings.TrimSpace(got) == "" {
			t.Errorf("%s: symbols produced empty text", lang)
		}
	}
}

func TestHTAudioTextConvertsUnionSymbol(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		name   string
		lang   string
		format string
		in     string
		want   string
	}{
		{
			name:   "markdown/en-US",
			lang:   "en-US",
			format: "markdown",
			in:     "H = A ∪ M ∪ O ∪ E ∪ C ∪ I ∪ h",
			want:   "H equals A union M union O union E union C union I union h.",
		},
		{
			name:   "html entity/es-ES",
			lang:   "es-ES",
			format: "html",
			in:     "<p>H = A &cup; M</p>",
			want:   "H igual A unión M.",
		},
		{
			name:   "html entity/pt-BR",
			lang:   "pt-BR",
			format: "html",
			in:     "<p>H = A &cup; M</p>",
			want:   "H igual A união M.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			txt := HTText{Text: tc.in, Format: tc.format}
			audioText := htTextToHumanText(&txt, tc.lang, false)
			audioText = htAdjustAudioStringBeforeWrite(audioText, tc.lang)
			if got := strings.TrimSpace(audioText); got != tc.want {
				t.Errorf("audio text for %q in %q = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTReplaceMathFallsBackToEnglish(t *testing.T) {
	useTempSource(t)

	got := htReplaceMath("2 x 3 + 1 = 7", "en-US")
	want := "2 times 3 plus 1 equals 7"
	if got != want {
		t.Errorf("htReplaceMath fallback = %q, want %q", got, want)
	}

	got = htReplaceMath("20 ÷ 4 = 5", "en-US")
	want = "20 divided by 4 equals 5"
	if got != want {
		t.Errorf("htReplaceMath division fallback = %q, want %q", got, want)
	}
}

func TestHTAdjustAudioStringBeforeWriteDivision(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "20 ÷ 4 = 5", want: "twenty divided by four equals five."},
		{lang: "es-ES", in: "20 ÷ 4 = 5", want: "veinte dividido por cuatro igual cinco."},
		{lang: "pt-BR", in: "20 ÷ 4 = 5", want: "vinte dividido por quatro igual cinco."},
	}

	for _, tc := range cases {
		t.Run(tc.lang, func(t *testing.T) {
			got := strings.TrimSpace(htAdjustAudioStringBeforeWrite(tc.in, tc.lang))
			if got != tc.want {
				t.Errorf("htAdjustAudioStringBeforeWrite(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTAudioTextConvertsDivisionSymbol(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		name   string
		lang   string
		format string
		in     string
		want   string
	}{
		{name: "markdown/en-US", lang: "en-US", format: "markdown", in: "20 ÷ 4 = 5", want: "twenty divided by four equals five."},
		{name: "markdown/es-ES", lang: "es-ES", format: "markdown", in: "20 ÷ 4 = 5", want: "veinte dividido por cuatro igual cinco."},
		{name: "markdown/pt-BR", lang: "pt-BR", format: "markdown", in: "20 ÷ 4 = 5", want: "vinte dividido por quatro igual cinco."},
		{name: "mathml/en-US", lang: "en-US", format: "html", in: "<math><mn>20</mn><mo>÷</mo><mn>4</mn><mo>=</mo><mn>5</mn></math>", want: "twenty divided by four equals five."},
		{name: "mathml/es-ES", lang: "es-ES", format: "html", in: "<math><mn>20</mn><mo>÷</mo><mn>4</mn><mo>=</mo><mn>5</mn></math>", want: "veinte dividido por cuatro igual cinco."},
		{name: "mathml/pt-BR", lang: "pt-BR", format: "html", in: "<math><mn>20</mn><mo>÷</mo><mn>4</mn><mo>=</mo><mn>5</mn></math>", want: "vinte dividido por quatro igual cinco."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			txt := HTText{Text: tc.in, Format: tc.format}
			audioText := htTextToHumanText(&txt, tc.lang, false)
			audioText = htAdjustAudioStringBeforeWrite(audioText, tc.lang)
			if got := strings.TrimSpace(audioText); got != tc.want {
				t.Errorf("audio text for %q in %q = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTAdjustAudioStringBeforeWrite(t *testing.T) {
	useRepoSource(t)

	got := htAdjustAudioStringBeforeWrite("O xadrez e 2 x 3", "pt-BR")
	if strings.Contains(got, "times adrez") || strings.Contains(got, "vezes adrez") {
		t.Errorf("word was corrupted: %q", got)
	}
	if !strings.Contains(got, "O xadrez e dois vezes três.") {
		t.Errorf("unexpected audio text: %q", got)
	}
}

func TestHTRemoveRedundantNumberParentheses(t *testing.T) {
	cases := []struct {
		name string
		lang string
		in   string
		want string
	}{
		{name: "english", lang: "en-US", in: "We used one (1), two (2), and three (3).", want: "We used one, two, and three."},
		{name: "english capitalized", lang: "en-US", in: "Multiplying by One (1).", want: "Multiplying by One."},
		{name: "english multiword", lang: "en-US", in: "twenty-one (21) and one hundred (100).", want: "twenty-one and one hundred."},
		{name: "english optional and", lang: "en-US", in: "one hundred and five (105).", want: "one hundred and five."},
		{name: "english optional and mismatched", lang: "en-US", in: "one hundred and five (106).", want: "one hundred and five (106)."},
		{name: "english multiword mismatch", lang: "en-US", in: "twenty-one (1).", want: "twenty-one (1)."},
		{name: "spanish", lang: "es-ES", in: "Multiplicar por uno (1) y dos (2).", want: "Multiplicar por uno y dos."},
		{name: "spanish multiword mismatch", lang: "es-ES", in: "treinta y uno (1).", want: "treinta y uno (1)."},
		{name: "spanish apocopated", lang: "es-ES", in: "multiplicar por un (1).", want: "multiplicar por un."},
		{name: "portuguese", lang: "pt-BR", in: "tabuada do zero (0) e do um (1).", want: "tabuada do zero e do um."},
		{name: "portuguese decimal", lang: "pt-BR", in: "um vírgula cinco (1,5).", want: "um vírgula cinco."},
		{name: "keeps unrelated parenthetical", lang: "en-US", in: "Table (1) shows one (1).", want: "Table (1) shows one."},
		{name: "keeps mismatched number", lang: "en-US", in: "one (2).", want: "one (2)."},
		{name: "keeps suffix of longer word", lang: "en-US", in: "someone (1).", want: "someone (1)."},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := htRemoveRedundantNumberParentheses(tc.in, tc.lang); got != tc.want {
				t.Errorf("htRemoveRedundantNumberParentheses(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTAdjustAudioStringBeforeWriteRemovesNumberGloss(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "We counted one (1).", want: "We counted one."},
		{lang: "es-ES", in: "Usamos uno (1).", want: "Usamos uno."},
		{lang: "pt-BR", in: "Usamos um (1).", want: "Usamos um."},
	}

	for _, tc := range cases {
		t.Run(tc.lang, func(t *testing.T) {
			got := strings.TrimSpace(htAdjustAudioStringBeforeWrite(tc.in, tc.lang))
			if got != tc.want {
				t.Errorf("htAdjustAudioStringBeforeWrite(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTConvertArabicNumbersToWords(t *testing.T) {
	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "0", want: "zero"},
		{lang: "en-US", in: "7", want: "seven"},
		{lang: "en-US", in: "21", want: "twenty one"},
		{lang: "en-US", in: "100", want: "one hundred"},
		{lang: "en-US", in: "105", want: "one hundred five"},
		{lang: "en-US", in: "1000", want: "one thousand"},
		{lang: "en-US", in: "1234", want: "one thousand two hundred thirty four"},
		{lang: "en-US", in: "1000000", want: "one million"},
		{lang: "en-US", in: "1,234", want: "one thousand two hundred thirty four"},
		{lang: "en-US", in: "1,234.56", want: "one thousand two hundred thirty four point five six"},
		{lang: "en-US", in: "000", want: "zero zero zero"},
		{lang: "en-US", in: "1,2,3", want: "one,two,three"},
		{lang: "en-US", in: "12,34", want: "twelve,thirty four"},
		{lang: "es-ES", in: "1,2,3", want: "uno,dos,tres"},
		{lang: "pt-BR", in: "1,2,3", want: "um,dois,três"},
		{lang: "en-US", in: "3.14", want: "three point one four"},
		{lang: "en-US", in: "007", want: "zero zero seven"},
		{lang: "en-US", in: "Chapter 2 has 15 pages.", want: "Chapter two has fifteen pages."},
		{lang: "en-US", in: "In the 19th century", want: "In the nineteenth century"},
		{lang: "en-US", in: "21st level", want: "twenty first level"},
		{lang: "en-US", in: "the 100th time", want: "the one hundredth time"},
		{lang: "en-US", in: "٠, ١, ٢, ٣, ٤, ٥, ٦, ٧, ٨, ٩", want: "sifr, wahid, ithnan, thalatha, arba'a, khamsa, sitta, sab'a, thamaniya, tis'a"},
		{lang: "es-ES", in: "٠, ١, ٢, ٣, ٤, ٥, ٦, ٧, ٨, ٩", want: "sifr, wahid, ithnan, thalatha, arba'a, khamsa, sitta, sab'a, thamaniya, tis'a"},
		{lang: "pt-BR", in: "٠, ١, ٢, ٣, ٤, ٥, ٦, ٧, ٨, ٩", want: "sifr, wahid, ithnan, thalatha, arba'a, khamsa, sitta, sab'a, thamaniya, tis'a"},
		{lang: "en-US", in: "۰۱۲", want: "sifr wahid ithnan"},
		{lang: "en-US", in: "The way the Arabs write: ٠, ١, ٢", want: "The way the Arabs write: sifr, wahid, ithnan"},
		{lang: "es-ES", in: "21", want: "veintiuno"},
		{lang: "es-ES", in: "31", want: "treinta y uno"},
		{lang: "es-ES", in: "100", want: "cien"},
		{lang: "es-ES", in: "101", want: "ciento uno"},
		{lang: "es-ES", in: "1000", want: "mil"},
		{lang: "es-ES", in: "21000", want: "veintiún mil"},
		{lang: "es-ES", in: "2000000", want: "dos millones"},
		{lang: "es-ES", in: "1,5", want: "uno coma cinco"},
		{lang: "es-ES", in: "1.234", want: "mil doscientos treinta y cuatro"},
		{lang: "pt-BR", in: "100", want: "cem"},
		{lang: "pt-BR", in: "101", want: "cento e um"},
		{lang: "pt-BR", in: "1234", want: "mil duzentos e trinta e quatro"},
		{lang: "pt-BR", in: "2000000", want: "dois milhões"},
		{lang: "pt-BR", in: "1,5", want: "um vírgula cinco"},
		{lang: "pt-BR", in: "1.234,56", want: "mil duzentos e trinta e quatro vírgula cinco seis"},
		{lang: "pt-BR", in: "Capítulo 3 com 27 páginas.", want: "Capítulo três com vinte e sete páginas."},
		{lang: "xx-XX", in: "42", want: "forty two"},
	}

	for _, tc := range cases {
		t.Run(tc.lang+"/"+tc.in, func(t *testing.T) {
			if got := htConvertArabicNumbersToWords(tc.in, tc.lang); got != tc.want {
				t.Errorf("htConvertArabicNumbersToWords(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTAdjustAudioStringBeforeWriteSpellsArabicDigits(t *testing.T) {
	useRepoSource(t)

	in := "The way the Arabs write: ٠, ١, ٢\n٠\n"
	want := "The way the Arabs write: sifr, wahid, ithnan.\nsifr.\n\n"
	if got := htAdjustAudioStringBeforeWrite(in, "en-US"); got != want {
		t.Errorf("htAdjustAudioStringBeforeWrite(%q, %q) = %q, want %q", in, "en-US", got, want)
	}
}

func TestHTAdjustAudioStringBeforeWriteKeepsNumericLines(t *testing.T) {
	useRepoSource(t)

	in := "007\n____________."
	want := "zero zero seven.\n"
	if got := htAdjustAudioStringBeforeWrite(in, "en-US"); got != want {
		t.Errorf("htAdjustAudioStringBeforeWrite(%q, %q) = %q, want %q", in, "en-US", got, want)
	}
}

func TestHTRemoveParentheticalGreekSymbols(t *testing.T) {
	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "phi (phi)", want: "phi"},
		{lang: "en-US", in: "theta (theta) and phi (phi)", want: "theta and phi"},
		{lang: "en-US", in: "the angle (phi) is measured", want: "the angle phi is measured"},
		{lang: "es-ES", in: "fi (fi)", want: "fi"},
		{lang: "pt-BR", in: "teta (teta)", want: "teta"},
	}
	for _, tc := range cases {
		if got := htRemoveParentheticalGreekSymbols(tc.in, tc.lang); got != tc.want {
			t.Errorf("htRemoveParentheticalGreekSymbols(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
		}
	}
}

func TestHTRemoveParentheticalSymbolGlosses(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "plus sign", in: "the plus sign (+)", want: "the plus sign"},
		{name: "minus sign", in: "the minus sign (-)", want: "the minus sign"},
		{name: "unicode minus", in: "the negative sign (−)", want: "the negative sign"},
		{name: "multiplication", in: "the multiplication symbol (×)", want: "the multiplication symbol"},
		{name: "division", in: "divided by (÷)", want: "divided by"},
		{name: "equality", in: "the equal sign (=)", want: "the equal sign"},
		{name: "comparison", in: "greater (>), smaller (<)", want: "greater, smaller"},
		{name: "much greater", in: "much greater (≫) symbol", want: "much greater symbol"},
		{name: "en dash minus", in: "minus sign (–)", want: "minus sign"},
		{name: "summation symbol", in: "summation symbol (∑)", want: "summation symbol"},
		{name: "button glyph", in: "press play (▶)", want: "press play"},
		{name: "question mark", in: "question (?)", want: "question"},
		{name: "list", in: "addition (+) and equality (=)", want: "addition and equality"},
		{name: "keeps expression", in: "2 x (3 + 4)", want: "2 x (3 + 4)"},
		{name: "keeps negative number", in: "the value (-1)", want: "the value (-1)"},
		{name: "keeps greek letter", in: "the angle (phi)", want: "the angle (phi)"},
		{name: "keeps label", in: "from her mother (X)", want: "from her mother (X)"},
		{name: "keeps number", in: "Table (1) shows one (1)", want: "Table (1) shows one (1)"},
		{name: "preserves lines", in: "plus (+)\nminus (-)", want: "plus\nminus"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := htRemoveParentheticalSymbolGlosses(tc.in); got != tc.want {
				t.Errorf("htRemoveParentheticalSymbolGlosses(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHTAdjustAudioStringBeforeWriteRemovesParentheticalSymbolGlosses(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "The plus sign (+)", want: "The plus sign."},
		{lang: "es-ES", in: "El signo más (+)", want: "El signo más."},
		{lang: "pt-BR", in: "O sinal de mais (+)", want: "O sinal de mais."},
		{lang: "en-US", in: "We use greater (>), smaller (<)", want: "We use greater, smaller."},
	}
	for _, tc := range cases {
		t.Run(tc.lang+"/"+tc.in, func(t *testing.T) {
			got := strings.TrimSpace(htAdjustAudioStringBeforeWrite(tc.in, tc.lang))
			if got != tc.want {
				t.Errorf("htAdjustAudioStringBeforeWrite(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestHTConvertDegrees(t *testing.T) {
	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "30°", want: "30 degrees"},
		{lang: "en-US", in: "180° O", want: "180 degrees O"},
		{lang: "es-ES", in: "40°C", want: "40 grados celsius"},
		{lang: "pt-BR", in: "180° O", want: "180 graus O"},
		{lang: "pt-BR", in: "100 °F", want: "100 graus fahrenheit"},
		{lang: "pt-BR", in: "1º ano", want: "1º ano"},
	}
	for _, tc := range cases {
		if got := htConvertDegrees(tc.in, tc.lang); got != tc.want {
			t.Errorf("htConvertDegrees(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
		}
	}
}

func TestHTAdjustAudioStringBeforeWriteSymbolsAndDegrees(t *testing.T) {
	useRepoSource(t)

	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "phi (<b>ϕ</b>)", want: "phi."},
		{lang: "en-US", in: "theta (<b>θ</b>) and phi (<b>ϕ</b>)", want: "theta and phi."},
		{lang: "en-US", in: "the angle (<b>ϕ</b>) is measured", want: "the angle phi is measured."},
		{lang: "pt-BR", in: "180° O", want: "cento e oitenta graus oeste."},
	}
	for _, tc := range cases {
		if got := strings.TrimSpace(htAdjustAudioStringBeforeWrite(tc.in, tc.lang)); got != tc.want {
			t.Errorf("htAdjustAudioStringBeforeWrite(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
		}
	}
}

func TestHTMarkdownToHTML(t *testing.T) {
	got := htMarkdownToHTML("# Title\n\nSome **bold** text.")
	if !strings.Contains(got, "<h1") || !strings.Contains(got, "Title") {
		t.Errorf("heading not rendered: %q", got)
	}
	if !strings.Contains(got, "<strong>bold</strong>") {
		t.Errorf("bold text not rendered: %q", got)
	}
}

func TestHTRemoveAsiaticCharacters(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "russian schyoty", in: "Schyoty (счёты)", want: "Schyoty"},
		{name: "russian matryoshka", in: "a (матрёшка) b", want: "a  b"},
		{name: "chinese", in: "China 中國 today", want: "China  today"},
		{name: "emoji", in: "hello 😀", want: "hello "},
		{name: "empty parentheses", in: "a ( ) b", want: "a  b"},
		{name: "arabic gloss", in: "Both are Banu Qasi (بنو قسي) [translation: descendants of Qasi].", want: "Both are Banu Qasi [translation: descendants of Qasi]."},
		{name: "arabic line", in: "بنو قسي.", want: "."},
		{name: "arabic inline with marks", in: "name \u200fبنو قسي\u200e here", want: "name  here"},
		{name: "arabic presentation forms", in: "x \uFEFB\uFDF2 y", want: "x  y"},
		{name: "arabic vowel marks", in: "short vowels \u064f, \u064e and \u0651 here", want: "short vowels ,  and  here"},
		{name: "latin transliteration kept", in: "Musa ibn Fortún, Awriya bint Musa", want: "Musa ibn Fortún, Awriya bint Musa"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := htRemoveAsiaticCharacters(tc.in); got != tc.want {
				t.Errorf("htRemoveAsiaticCharacters(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHTHasAlphabet(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{in: "Hello", want: true},
		{in: "ação", want: true},
		{in: "α", want: true},
		{in: "1 / 1.", want: false},
		{in: "____________.", want: false},
		{in: "× 2.", want: false},
		{in: "  ", want: false},
	}

	for _, tc := range cases {
		if got := htHasAlphabet(tc.in); got != tc.want {
			t.Errorf("htHasAlphabet(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestHTRemoveLinesWithoutAlphabet(t *testing.T) {
	in := "Hello listeners.\n1 / 1.\n____________.\n\nSegunda linha.\n× 2.\n"
	want := "Hello listeners.\n\nSegunda linha.\n"
	if got := htRemoveLinesWithoutAlphabet(in); got != want {
		t.Errorf("htRemoveLinesWithoutAlphabet(%q) = %q, want %q", in, got, want)
	}
}

func TestHTWriteAudioFileDropsLinesWithoutAlphabet(t *testing.T) {
	dir := useTempSource(t)

	in := "Hello listeners.\n1 / 1.\n____________.\n\nSecond line.\n"
	if err := htWriteAudioFile("readable", "en-US", in); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "audios", "readable_en-US.txt")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "Hello listeners.\n\nSecond line.\n"
	if string(got) != want {
		t.Errorf("audio content = %q, want %q", string(got), want)
	}
}

func TestHTRemoveHTMLTags(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "tags", in: "<p>Hello <b>world</b></p>", want: "Hello world"},
		{name: "comparison symbols", in: "0 < 1 and 2 > 1", want: "0 < 1 and 2 > 1"},
		{name: "svg", in: "a<svg><text>x</text></svg>b", want: "ab"},
		{name: "style", in: "a<style>.x{color:red}</style>b", want: "ab"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := htRemoveHTMLTags(tc.in); got != tc.want {
				t.Errorf("htRemoveHTMLTags(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestHTRemoveSVGAndStyleBlocks(t *testing.T) {
	if got := htRemoveSVGBlocks("a<svg><text>x</text></svg>b"); got != "ab" {
		t.Errorf("htRemoveSVGBlocks = %q, want %q", got, "ab")
	}
	if got := htRemoveStyleBlocks("a<style>.x{}</style>b"); got != "ab" {
		t.Errorf("htRemoveStyleBlocks = %q, want %q", got, "ab")
	}
}

func TestHTAdjustTrailingDots(t *testing.T) {
	in := "Hello..\n.\n\n\nWorld...\n"
	want := "Hello.\n\nWorld.\n"
	if got := htAdjustTrailingDots(in); got != want {
		t.Errorf("htAdjustTrailingDots(%q) = %q, want %q", in, got, want)
	}
}

func TestHTGetLastChar(t *testing.T) {
	cases := []struct {
		in   string
		want rune
		ok   bool
	}{
		{in: "", want: 0, ok: false},
		{in: "   ", want: 0, ok: false},
		{in: "abc.", want: '.', ok: true},
		{in: "abc? ", want: '?', ok: true},
		{in: "ação", want: 'o', ok: true},
	}
	for _, tc := range cases {
		got, ok := htGetLastChar(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("htGetLastChar(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestHTRomanToInt(t *testing.T) {
	cases := map[string]int{
		"I": 1, "IV": 4, "IX": 9, "XL": 40, "XC": 90,
		"CD": 400, "CM": 900, "MCMXCIV": 1994,
	}
	for roman, want := range cases {
		if got := htRomanToInt(roman); got != want {
			t.Errorf("htRomanToInt(%q) = %d, want %d", roman, got, want)
		}
	}
}

func TestHTReplaceRoman(t *testing.T) {
	got := htReplaceRoman("(Part IV) and (Parte IX) and (Part XIII)")
	want := "(Part 4) and (Parte 9) and (Part 13)"
	if got != want {
		t.Errorf("htReplaceRoman = %q, want %q", got, want)
	}
}

func TestHTConvertFunctionAbbreviation(t *testing.T) {
	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "cos(x)", want: "cosine of x"},
		{lang: "es-ES", in: "tan(x)", want: "tangente de x"},
		{lang: "pt-BR", in: "sen(x)", want: "seno de x"},
		{lang: "en-US", in: "sqrt(16)", want: "square root of 16"},
		{lang: "pt-BR", in: "x ao quadrado (y)", want: "x ao quadrado de y"},
	}
	for _, tc := range cases {
		if got := htConvertFunctionAbbreviation(tc.in, tc.lang); got != tc.want {
			t.Errorf("htConvertFunctionAbbreviation(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
		}
	}
}

func TestHTConvertSuperscript(t *testing.T) {
	cases := []struct {
		lang string
		in   string
		want string
	}{
		{lang: "en-US", in: "x²", want: "x squared"},
		{lang: "pt-BR", in: "x³", want: "x ao cubo"},
		{lang: "es-ES", in: "x⁴", want: "x a la cuarta potencia"},
		{lang: "en-US", in: "a&sup2;", want: "a squared"},
	}
	for _, tc := range cases {
		if got := htConvertSuperscript(tc.in, tc.lang); got != tc.want {
			t.Errorf("htConvertSuperscript(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
		}
	}
}

func TestHTConvertGreekLetter(t *testing.T) {
	if got := htConvertGreekLetter("α", "en-US"); got != "alpha" {
		t.Errorf("alpha en = %q", got)
	}
	if got := htConvertGreekLetter("α", "pt-BR"); got != "alfa" {
		t.Errorf("alpha pt = %q", got)
	}
	if got := htConvertGreekLetter("θ", "pt-BR"); got != "teta" {
		t.Errorf("theta pt = %q", got)
	}
	if got := htConvertGreekLetter("Z", "en-US"); got != "Z" {
		t.Errorf("unknown letter = %q", got)
	}
}

func TestHTConvertTemperatures(t *testing.T) {
	en := htConvertTemperatures("25 C (77 F)", "en-US")
	for _, part := range []string{"25 degrees celsius", "77 degrees fahrenheit", "which correspond to"} {
		if !strings.Contains(en, part) {
			t.Errorf("en temperature %q missing %q", en, part)
		}
	}

	pt := htConvertTemperatures("-5 C (23 F)", "pt-BR")
	for _, part := range []string{"5 graus celsius", "negativos", "que correspondem a", "23 graus fahrenheit"} {
		if !strings.Contains(pt, part) {
			t.Errorf("pt temperature %q missing %q", pt, part)
		}
	}
}

func TestHTSuperscriptToWord(t *testing.T) {
	cases := []struct {
		exp  string
		lang string
		want string
	}{
		{exp: "2", lang: "en-US", want: " squared"},
		{exp: "3", lang: "pt-BR", want: " ao cubo"},
		{exp: "4", lang: "es-ES", want: " a la cuarta potencia"},
		{exp: "12", lang: "en-US", want: " to the 12 power"},
	}
	for _, tc := range cases {
		if got := htSuperscriptToWord(tc.exp, tc.lang); got != tc.want {
			t.Errorf("htSuperscriptToWord(%q, %q) = %q, want %q", tc.exp, tc.lang, got, tc.want)
		}
	}
}

func TestHTRemoveDuplicateParentheses(t *testing.T) {
	cases := map[string]string{
		"x (x)":           "x",
		"x ( x )":         "x",
		"x (y)":           "x (y)",
		"a (a) and b (b)": "a and b",
	}
	for in, want := range cases {
		if got := htRemoveDuplicateParentheses(in); got != want {
			t.Errorf("htRemoveDuplicateParentheses(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHTReplaceAllExceptions(t *testing.T) {
	got := htReplaceAllExceptions("(#) α ℕ x (x)", "en-US")
	for _, unwanted := range []string{"(#)", "ℕ", "(x)"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("htReplaceAllExceptions output %q still contains %q", got, unwanted)
		}
	}
	if !strings.Contains(got, "alpha") {
		t.Errorf("htReplaceAllExceptions output %q missing alpha", got)
	}
}

func TestHTTextIntroductions(t *testing.T) {
	if got := htTextHTMLMarriageIntroduction("Ana", "theory"); !strings.Contains(got, "Ana") {
		t.Errorf("marriage theory intro = %q", got)
	}
	if got := htTextHTMLMarriageIntroduction("Ana", "official"); !strings.Contains(got, "Ana") {
		t.Errorf("marriage official intro = %q", got)
	}
	if got := htTextFamilyIntroduction("Family"); !strings.Contains(got, "Family") {
		t.Errorf("family intro = %q", got)
	}
	if got := htTextPersonIntroduction("Person"); !strings.Contains(got, "Person") {
		t.Errorf("person intro = %q", got)
	}
}

func TestHTTextChildIntroduction(t *testing.T) {
	cases := []struct {
		lang, childType, parent1, parent2, child, want string
	}{
		{"en-US", "", "John", "Mary", "Child", "<p>John and Mary are the parents of Child "},
		{"en-US", "hypothesis", "John", "Mary", "Child", "<p>Hypothetically John and Mary are the parents of Child "},
		{"pt-BR", "", "João", "Maria", "Filho", "<p>João e Maria são os pais de Filho "},
		{"es-ES", "hypothesis", "Juan", "María", "Hijo", "<p>Hipotéticamente Juan y María son los padres de Hijo "},
	}
	for _, tc := range cases {
		if got := htTextChildIntroduction(tc.lang, tc.parent1, tc.parent2, tc.child, tc.childType); got != tc.want {
			t.Errorf("htTextChildIntroduction(%q) = %q, want %q", tc.lang, got, tc.want)
		}
	}
}

func TestHTTextParentsIntroduction(t *testing.T) {
	cases := []struct {
		lang, sex, parent1, parent2, want string
	}{
		{"en-US", "male", "John", "Mary", "Son of John and Mary."},
		{"en-US", "female", "John", "Mary", "Daughter of John and Mary."},
		{"pt-BR", "masculino", "João", "Maria", "Filho de João e Maria."},
		{"pt-BR", "feminino", "João", "Maria", "Filha de João e Maria."},
		{"es-ES", "masculino", "Juan", "María", "Hijo de Juan y María."},
		{"es-ES", "feminino", "Juan", "María", "Hija de Juan y María."},
	}
	for _, tc := range cases {
		if got := htTextParentsIntroduction(tc.lang, tc.sex, tc.parent1, tc.parent2); !strings.Contains(got, tc.want) {
			t.Errorf("htTextParentsIntroduction(%q, %q) = %q, want it to contain %q", tc.lang, tc.sex, got, tc.want)
		}
	}
}

func TestHTTextParentsIntroductionPanicsOnInvalidSex(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for invalid sex")
		}
	}()
	htTextParentsIntroduction("en-US", "invalid", "John", "Mary")
}

func TestHTLocalHTML2Text(t *testing.T) {
	old := commonKeywords[55]
	commonKeywords[55] = "Reflection"
	t.Cleanup(func() { commonKeywords[55] = old })

	got := htLocalHTML2Text("<p>Text</p><div class=\"first_steps_reflection\" id=\"myFirstReflection\">Question</div>", "en-US")
	if !strings.Contains(got, "Text") || !strings.Contains(got, "Reflection") {
		t.Errorf("htLocalHTML2Text = %q", got)
	}
}

func TestHTHTML2Text(t *testing.T) {
	t.Run("simple html", func(t *testing.T) {
		got, err := htHTML2Text("<p>Hello <b>world</b></p>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(got) != "Hello world" {
			t.Errorf("got %q", got)
		}
	})

	t.Run("external link", func(t *testing.T) {
		got, err := htHTML2Text(`<a href="https://example.com">Example</a>`, "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "Example (https://example.com)") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("internal navigation link", func(t *testing.T) {
		got, err := htHTML2Text(`<a href="index.html?page=class_content&arg=first_steps_menu">First Steps</a>`, "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(got, "index.html") || strings.Contains(got, "class_content") {
			t.Errorf("internal link leaked: %q", got)
		}
		if strings.TrimSpace(got) != "First Steps" {
			t.Errorf("anchor text not preserved: %q", got)
		}
	})

	t.Run("absolute internal navigation link", func(t *testing.T) {
		got, err := htHTML2Text(`<a href="https://historytracers.org/index.html?page=physics">Physics</a>`, "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(got, "index.html") || strings.Contains(got, "historytracers.org") {
			t.Errorf("internal link leaked: %q", got)
		}
		if strings.TrimSpace(got) != "Physics" {
			t.Errorf("anchor text not preserved: %q", got)
		}
	})

	t.Run("hidden content", func(t *testing.T) {
		got, err := htHTML2Text("<p>Visible</p><script>hidden()</script><style>.x{}</style>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(got, "hidden") || strings.Contains(got, ".x{}") {
			t.Errorf("hidden content leaked: %q", got)
		}
	})

	t.Run("math fraction", func(t *testing.T) {
		mathKeywords = nil
		got, err := htHTML2Text("<math><mfrac><mn>1</mn><mn>2</mn></mfrac></math>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "1 dividido por 2") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("math fraction with composite numerator", func(t *testing.T) {
		got, err := htHTML2Text("<math><mfrac><mrow><mn>1</mn><mo>+</mo><mn>1</mn></mrow><mn>2</mn></mfrac></math>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "(1 + 1) dividido por 2") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("math fraction with composite denominator", func(t *testing.T) {
		got, err := htHTML2Text("<math><mfrac><mn>1</mn><mrow><mn>2</mn><mo>×</mo><mn>3</mn></mrow></mfrac></math>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "1 dividido por (2 × 3)") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("nested math fractions", func(t *testing.T) {
		got, err := htHTML2Text("<math><mfrac><mfrac><mn>b</mn><mn>c</mn></mfrac><mfrac><mn>a</mn><mn>c</mn></mfrac></mfrac></math>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "(b dividido por c) dividido por (a dividido por c)") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("markdown fraction", func(t *testing.T) {
		html := htMarkdownToHTML("half (1/2) and 3/3")
		got, err := htHTML2Text(html, "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "half ( 1 dividido por 2 )") || !strings.Contains(got, "3 dividido por 3") {
			t.Errorf("got %q", got)
		}
		if strings.Contains(got, "⁄") || strings.Contains(got, "( 2 )") {
			t.Errorf("fraction slash was not converted: %q", got)
		}
	})

	t.Run("adjacent math fractions are multiplied", func(t *testing.T) {
		got, err := htHTML2Text("<math><mfrac><mn>b</mn><mn>c</mn></mfrac><mfrac><mn>c</mn><mn>a</mn></mfrac></math>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "(b dividido por c) × (c dividido por a)") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("math fraction with localized division", func(t *testing.T) {
		old := mathKeywords
		mathKeywords = make([]string, 37)
		mathKeywords[36] = "divided by"
		t.Cleanup(func() { mathKeywords = old })

		got, err := htHTML2Text("<math><mfrac><mrow><mn>3</mn><mo>×</mo><mn>1</mn></mrow><mrow><mn>3</mn><mo>×</mo><mn>2</mn></mrow></mfrac></math>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "(3 × 1) divided by (3 × 2)") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("math superscript", func(t *testing.T) {
		got, err := htHTML2Text("<math><msup><mi>c</mi><mn>2</mn></msup></math>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, "c squared") {
			t.Errorf("got %q", got)
		}
	})

	t.Run("html superscript", func(t *testing.T) {
		got, err := htHTML2Text("<p>E = mc<sup>2</sup></p>", "en-US")
		if err != nil {
			t.Fatal(err)
		}
		// The power is converted to words later, like "mc²" written in the text.
		if !strings.Contains(got, "mc²") {
			t.Errorf("got %q", got)
		}
	})
}

func TestHTIsInternalContentLink(t *testing.T) {
	cases := []struct {
		href string
		want bool
	}{
		{href: "index.html?page=class_content&arg=first_steps_menu", want: true},
		{href: "./index.html?page=physics", want: true},
		{href: "../index.html", want: true},
		{href: "/index.html?page=first_steps", want: true},
		{href: "https://historytracers.org/index.html?page=physics", want: true},
		{href: "https://www.historytracers.org/index.html?page=families", want: true},
		{href: "?page=physics", want: true},
		{href: "./?page=class_content&arg=first_steps_menu", want: true},
		{href: "https://www.historytracers.org/?page=gallery", want: true},
		{href: "https://example.com/?page=physics", want: false},
		{href: "https://example.com/index.html", want: false},
		{href: "https://historytracers.org/images/logo.png", want: false},
		{href: "mailto:contact@historytracers.org", want: false},
		{href: "", want: false},
	}
	for _, tc := range cases {
		if got := htIsInternalContentLink(tc.href); got != tc.want {
			t.Errorf("htIsInternalContentLink(%q) = %v, want %v", tc.href, got, tc.want)
		}
	}
}

func TestHTIsInteractiveApp(t *testing.T) {
	if !htIsInteractiveApp(`<canvas id="sorobanCanvas"></canvas>`) {
		t.Error("soroban should be interactive")
	}
	if !htIsInteractiveApp(`<div class="yupana-panel"></div>`) {
		t.Error("yupana should be interactive")
	}
	if htIsInteractiveApp("<p>plain text</p>") {
		t.Error("plain text should not be interactive")
	}
}

func TestHTTextToHumanTextSkipsHiddenAndGameText(t *testing.T) {
	boneGame := `<p class="desc">Visible caption.</p>` +
		`<div class="htBoneWrap"><p id="htBonePrompt">Dedos levantados O osso Setas.</p>` +
		`<button type="button">Nova prática</button>` +
		`<p id="htBoneCongrats" style="display: none;">Parabéns! As marcas no osso coincidem com a soma!</p>` +
		`<p class="desc">As setas ao lado do osso adicionam ou removem marcas.</p>` +
		`<span id="htBoneHandAltTpl" class="text-store">Mão com {n} dedos levantados</span></div>` +
		`<p>After text.</p>`
	got := htTextToHumanText(&HTText{Text: boneGame, Format: "html"}, "pt-BR", false)
	for _, want := range []string{"Visible caption.", "After text."} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	for _, absent := range []string{
		"Dedos levantados", "O osso", "Setas", "Nova prática",
		"Parabéns!", "As setas ao lado do osso", "Mão com {n}",
	} {
		if strings.Contains(got, absent) {
			t.Errorf("game text %q leaked into audio: %q", absent, got)
		}
	}

	hiddenStore := `<p><span id="htZoomImageMsg"></span></p>` +
		`<div class="text-store" style="display:none"><span>Nova prática</span></div>` +
		`<p hidden>O osso</p>` +
		`<p>Visible prerequisites.</p>`
	got = htTextToHumanText(&HTText{Text: hiddenStore, Format: "html"}, "pt-BR", false)
	if !strings.Contains(got, "Visible prerequisites.") {
		t.Errorf("visible text missing: %q", got)
	}
	if strings.Contains(got, "Nova prática") || strings.Contains(got, "O osso") {
		t.Errorf("hidden text leaked into audio: %q", got)
	}

	atwGame := `<div class="atw-game" data-atw="bones"><p>Dedos levantados O osso Setas.</p></div>`
	got = htTextToHumanText(&HTText{Text: atwGame, Format: "html"}, "pt-BR", false)
	if strings.TrimSpace(got) != "" {
		t.Errorf("atw game markup was not skipped: %q", got)
	}

	// Malformed game markup ("<p><h3>...") can leave labels and inline
	// elements as direct siblings of form controls under body.
	malformed := `<p><h3>The game</h3>Select a level: <select id="sequenceOrder"></select></p>` +
		`<p>Select a numerical system: <input type="radio" value="ha"> Hindu-Arabic <input type="radio" value="yupana"><i>Yupana</i></p>` +
		`<p class="desc">Attribution text.</p>`
	got = htTextToHumanText(&HTText{Text: malformed, Format: "html"}, "en-US", false)
	if !strings.Contains(got, "The game") || !strings.Contains(got, "Attribution text.") {
		t.Errorf("visible text missing from malformed game markup: %q", got)
	}
	for _, absent := range []string{"Select a level", "Select a numerical system", "Hindu-Arabic", "Yupana"} {
		if strings.Contains(got, absent) {
			t.Errorf("game control label %q leaked into audio: %q", absent, got)
		}
	}

	// Interactive Yupana game tables are skipped, but their caption remains.
	yupanaTable := `<table id="yupana0" class="tawapukllay"><tr><th><i>Yupana</i></th><th>Left Hand</th><th>Right Hand</th><th>Arrows</th></tr>` +
		`<tr id="tf1"><td id="tc1f1"><span class="dot five_dot_c1_up"></span></td><td><i class="fa-solid fa-caret-up" id="traineeUp0"></i></td></tr></table>` +
		`<p class="desc">Table 1: Representation of a Yupana line.</p>`
	got = htTextToHumanText(&HTText{Text: yupanaTable, Format: "html"}, "en-US", false)
	if !strings.Contains(got, "Table 1: Representation of a Yupana line.") {
		t.Errorf("table caption missing: %q", got)
	}
	for _, absent := range []string{"Left Hand", "Right Hand", "Arrows", "Yupana Left"} {
		if strings.Contains(got, absent) {
			t.Errorf("game table text %q leaked into audio: %q", absent, got)
		}
	}

	// A static content table that reuses the Yupana styling name is kept.
	staticTable := `<table id="yupana0" class="tawapukllay htCompact"><tr><th>King</th><th>Order</th></tr>` +
		`<tr><td>Yax Pasaj Chan Yopaat</td><td>K'iin</td></tr></table>`
	got = htTextToHumanText(&HTText{Text: staticTable, Format: "html"}, "en-US", false)
	if !strings.Contains(got, "Yax Pasaj Chan Yopaat") || !strings.Contains(got, "K'iin") {
		t.Errorf("static content table was skipped: %q", got)
	}

	// Interactive UI controls and dynamic hand-counting tables are skipped.
	for _, uiBlock := range []struct {
		html   string
		absent string
	}{
		{`<p class="htLongDivisionFormat"><b>Division format:</b> <button type="button">Result below</button></p>`, "Division format"},
		{`<table class="tawapukllay mesoNumTable" id="tblHandsCounting"><tr><th>Left hand</th><th>Right hand</th></tr></table>`, "Left hand"},
	} {
		got = htTextToHumanText(&HTText{Text: uiBlock.html, Format: "html"}, "en-US", false)
		if strings.Contains(got, uiBlock.absent) {
			t.Errorf("interactive UI %q leaked into audio: %q", uiBlock.absent, got)
		}
	}

	// Markdown heading ids and content classes must not be mistaken for game
	// markup (e.g. "the-game", "comparing", "htSlideRefs").
	for _, keep := range []struct {
		name string
		html string
		want string
	}{
		{"heading game", htMarkdownToHTML("#### The Game"), "The Game"},
		{"heading bones", htMarkdownToHTML("#### In Africa: Practicing with Bones"), "In Africa: Practicing with Bones"},
		{"heading comparing", htMarkdownToHTML("#### Comparing"), "Comparing"},
		{"gallery refs", `<div class="htSlideRefs"><b>Related content:</b><ul><li>Item</li></ul></div>`, "Related content"},
		{"smartphone text", `<span class="smGameTextTitleSize">Title</span>`, "Title"},
	} {
		text, err := htHTML2Text(keep.html, "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(text, keep.want) {
			t.Errorf("%s: missing %q in %q", keep.name, keep.want, text)
		}
	}
}

func TestHTTextToHumanText(t *testing.T) {
	txt := &HTText{Text: "<p>Hello <b>world</b> (<htcite0>)</p>", Format: "html", ImgDesc: "Figure 1"}
	got := htTextToHumanText(txt, "en-US", false)
	if !strings.Contains(got, "Hello world") {
		t.Errorf("missing text: %q", got)
	}
	if strings.Contains(got, "htcite") {
		t.Errorf("citation marker leaked: %q", got)
	}
	if !strings.Contains(got, "Figure 1") {
		t.Errorf("missing image description: %q", got)
	}

	md := &HTText{Text: "**Bold** text", Format: "markdown"}
	if got := htTextToHumanText(md, "en-US", false); !strings.Contains(got, "Bold") {
		t.Errorf("markdown text missing: %q", got)
	}

	internalLink := &HTText{Text: "[Physics](https://historytracers.org/index.html?page=physics)", Format: "markdown"}
	got = htTextToHumanText(internalLink, "en-US", false)
	if strings.Contains(got, "index.html") || strings.Contains(got, "historytracers.org") {
		t.Errorf("internal markdown link leaked: %q", got)
	}
	if !strings.Contains(got, "Physics") {
		t.Errorf("markdown link text missing: %q", got)
	}

	dated := &HTText{Text: "Year <htdate0>", Format: "markdown", FillDates: []HTDate{{DateType: "gregory", Year: "2024", Month: "2", Day: "29"}}, PostMention: " END"}
	got = htTextToHumanText(dated, "en-US", false)
	if strings.Count(got, "END") != 1 {
		t.Errorf("post mention repeated: %q", got)
	}

	plain := &HTText{Text: "Plain text", Format: "markdown", PostMention: " END"}
	got = htTextToHumanText(plain, "en-US", false)
	if !strings.HasSuffix(got, "END") {
		t.Errorf("post mention missing without dates: %q", got)
	}
}

func TestHTOverwriteDates(t *testing.T) {
	dates := []HTDate{
		{DateType: "gregory", Year: "2024", Month: "2", Day: "29"},
		{DateType: "gregory", Year: "-500", Month: "-1", Day: "-1"},
	}
	got := htOverwriteDates("<htdate0> and <htdate1>", dates, " End.", "en-US", false)
	if !strings.Contains(got, "February 29, 2024") || !strings.Contains(got, "500 B.E.C.") {
		t.Errorf("htOverwriteDates = %q", got)
	}
	if !strings.HasSuffix(got, " End.") {
		t.Errorf("post mention missing: %q", got)
	}
	if got := htOverwriteDates("unchanged", nil, "", "en-US", false); got != "unchanged" {
		t.Errorf("empty dates changed text: %q", got)
	}
}

func TestHTBuildSMGameAudioText(t *testing.T) {
	tests := []struct {
		name      string
		lang      string
		blocks    []HTText
		want      []string
		wantEmpty bool
		absent    []string
	}{
		{
			name:      "empty block",
			lang:      "en-US",
			blocks:    []HTText{{Text: ""}},
			want:      nil,
			wantEmpty: true,
		},
		{
			name:   "html tags and entities",
			lang:   "en-US",
			blocks: []HTText{{Text: "<p>Hello <b>world</b></p><p>tom &amp; jerry</p>", Format: "html"}},
			want:   []string{"Hello world", "tom and jerry"},
			absent: []string{"<", ">"},
		},
		{
			name:   "markdown heading and emphasis",
			lang:   "en-US",
			blocks: []HTText{{Text: "#### Philosophizing\n\nA **bold** and *italic* text.", Format: "markdown"}},
			want:   []string{"Philosophizing", "A bold and italic text."},
			absent: []string{"#", "*"},
		},
		{
			name:   "markdown highlight",
			lang:   "en-US",
			blocks: []HTText{{Text: "He said that ===he did not know===", Format: "markdown"}},
			want:   []string{"He said that he did not know"},
			absent: []string{"="},
		},
		{
			name:   "markdown links and lists",
			lang:   "en-US",
			blocks: []HTText{{Text: "- see [Physics](https://www.historytracers.org/index.html?page=physics)\n- next", Format: "markdown"}},
			want:   []string{"see Physics", "next"},
			absent: []string{"[", "]", "index.html", "http"},
		},
		{
			name:   "dates and citations",
			lang:   "en-US",
			blocks: []HTText{{Text: "Year <htdate0> (<htcite0>)", Format: "markdown", FillDates: []HTDate{{DateType: "gregory", Year: "2024", Month: "2", Day: "29"}}}},
			want:   []string{"Year February 29, 2024"},
			absent: []string{"htdate", "htcite"},
		},
		{
			name:      "interactive app",
			lang:      "en-US",
			blocks:    []HTText{{Text: `<div class="yupana-panel">Interactive content</div>`, Format: "html"}},
			want:      nil,
			wantEmpty: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := htBuildSMGameAudioText(tc.blocks, tc.lang)
			if tc.wantEmpty && got != "" {
				t.Errorf("expected no audio output, got %q", got)
			}
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in %q", want, got)
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(got, absent) {
					t.Errorf("unexpected %q in %q", absent, got)
				}
			}
		})
	}
}

func TestHTParseIndexText(t *testing.T) {
	idx := &ClassIdx{
		Title: "Index",
		Content: []ClassContent{
			{HTMLValue: []HTText{{Text: "<p>Intro text</p>", Format: "html"}}},
			{Value: []ClassContentValue{{Name: "Group", Desc: "Description"}}},
		},
	}
	got := htParseIndexText(idx, "en-US")
	if !strings.Contains(got, "Index") || !strings.Contains(got, "Intro text") || !strings.Contains(got, "Group") || !strings.Contains(got, "Description") {
		t.Errorf("htParseIndexText = %q", got)
	}
}

func TestHTParseIndexTextKeepsLinkListParagraphs(t *testing.T) {
	links := []HTText{
		{Text: `<p><b><a href="?page=math_games">Math Games</a></b>: Practice mathematics.</p>`, Format: "html"},
		{Text: `<p><b><a href="?page=text_game">Text Games</a></b>: Practice letters.</p>`, Format: "html"},
		{Text: "**Historical Game**: Compare documents.", Format: "markdown"},
	}
	want := "Math Games : Practice mathematics.\n\nText Games : Practice letters.\n\nHistorical Game : Compare documents."

	got := htParseIndexText(&ClassIdx{Title: "Index", Content: []ClassContent{{HTMLValue: links}}}, "en-US")
	if !strings.Contains(got, want) {
		t.Errorf("htParseIndexText = %q, want it to contain %q", got, want)
	}

	got = htTextFamilyIndex(&IdxFamilyContent{HTMLValue: links}, "en-US")
	if !strings.Contains(got, want) {
		t.Errorf("htTextFamilyIndex = %q, want it to contain %q", got, want)
	}
}

func TestHTTextFamily(t *testing.T) {
	oldMarriages := familyMarriagesMap
	oldFamilyTop := defaultFamilyTop
	familyMarriagesMap = make(map[string]string)
	defaultFamilyTop = ""
	t.Cleanup(func() {
		familyMarriagesMap = oldMarriages
		defaultFamilyTop = oldFamilyTop
	})

	family := &Family{
		Title:  "Family Title",
		Common: []HTText{{Text: "<p>Common text</p>", Format: "html"}},
	}
	got := htTextFamily(family, "en-US")
	if !strings.Contains(got, "Family Title.") || !strings.Contains(got, "Common text") {
		t.Errorf("htTextFamily = %q", got)
	}
}

func TestHTTextFamilyIndex(t *testing.T) {
	htmlIndex := &IdxFamilyContent{
		HTMLValue: []HTText{{Text: "<p>HTML entry</p>", Format: "html"}},
	}
	if got := htTextFamilyIndex(htmlIndex, "en-US"); !strings.Contains(got, "HTML entry") {
		t.Errorf("HTML family index = %q", got)
	}

	valueIndex := &IdxFamilyContent{
		Value: []IdxFamilyValue{{Name: "Person", Desc: "Description"}},
	}
	got := htTextFamilyIndex(valueIndex, "en-US")
	if !strings.Contains(got, "Person") || !strings.Contains(got, "Description") {
		t.Errorf("value family index = %q", got)
	}

	if got := htTextFamilyIndex(&IdxFamilyContent{}, "en-US"); got != "" {
		t.Errorf("empty family index = %q, want empty", got)
	}
}

func TestHTConvertIndexTextToAudio(t *testing.T) {
	dir := useTempSource(t)
	langDir := filepath.Join(dir, "lang", "en-US")
	if err := os.MkdirAll(langDir, 0755); err != nil {
		t.Fatal(err)
	}

	index := ClassIdx{
		Title:      "Audio Index",
		Type:       "index",
		LastUpdate: []string{""},
		Content: []ClassContent{
			{ID: "introduction", HTMLValue: []HTText{{Text: "<p>Hello listeners</p>", Format: "html"}}},
		},
	}
	payload, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	indexPath := filepath.Join(langDir, "audio_index.json")
	if err := os.WriteFile(indexPath, payload, 0644); err != nil {
		t.Fatal(err)
	}

	htConvertIndexTextToAudio("audio_index", indexPath, "en-US")

	audioPath := filepath.Join(dir, "audios", "audio_index_en-US.txt")
	audio, err := os.ReadFile(audioPath)
	if err != nil {
		t.Fatalf("audio file was not created: %v", err)
	}
	if !strings.Contains(string(audio), "Hello listeners") {
		t.Errorf("audio content = %q", string(audio))
	}
}

func TestHTConvertSMGameToAudio(t *testing.T) {
	dir := useTempSource(t)

	for _, lang := range htLangPaths {
		langDir := filepath.Join(dir, "common", "src", "smartphone", lang)
		if err := os.MkdirAll(langDir, 0755); err != nil {
			t.Fatal(err)
		}
		game := SMGameFile{
			Title: "Smartphone",
			Type:  "sm_game",
			Content: []SMGameContent{
				{ID: testUUID1, Text: []HTText{{Text: "<p>Screen text</p>"}}},
				{ID: testUUID2, Text: []HTText{{Text: ""}}},
			},
		}
		payload, err := json.Marshal(game)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(langDir, testUUID3+".json")
		if err := os.WriteFile(path, payload, 0644); err != nil {
			t.Fatal(err)
		}
	}

	htConvertSMGameToAudio()

	for _, lang := range htLangPaths {
		audioPath := filepath.Join(dir, "audios", testUUID3+"_"+testUUID1+"_"+lang+".txt")
		audio, err := os.ReadFile(audioPath)
		if err != nil {
			t.Fatalf("audio for %s was not created: %v", lang, err)
		}
		if !strings.Contains(string(audio), "Screen text") {
			t.Errorf("audio content for %s = %q", lang, string(audio))
		}

		emptyPath := filepath.Join(dir, "audios", testUUID3+"_"+testUUID2+"_"+lang+".txt")
		if _, err := os.Stat(emptyPath); !os.IsNotExist(err) {
			t.Errorf("empty screen should not produce audio for %s", lang)
		}
	}
}

func TestHTContentWithoutPlaceholderTags(t *testing.T) {
	original := `<p><span id="htZoomImageMsg"></span></p><p><span id="htChartMsg"></span></p><p><span id="htAgeMsg"></span></p><p><span id="htAmericaAbyaYalaMsg"></span> (<htcite0>).</p><p style="font-style: italic;" id="htChinaZhongguo"></p><p id="htJapanNipponNihonKoku"></p><p><h3>Prerequisites</h3>Keep this text.</p>`
	content := []ClassTemplateContent{{ID: "common_prerequisites", Text: []HTText{{Text: original, Format: "html", PostMention: "."}}}}

	got := htContentWithoutPlaceholderTags(content)

	want := `<p></p><p></p><p></p><p></p><p><h3>Prerequisites</h3>Keep this text.</p>`
	if got[0].Text[0].Text != want {
		t.Errorf("text = %q, want %q", got[0].Text[0].Text, want)
	}
	if got[0].ID != "common_prerequisites" || got[0].Text[0].Format != "html" || got[0].Text[0].PostMention != "." {
		t.Errorf("other fields changed: %+v", got[0])
	}
	if content[0].Text[0].Text != original {
		t.Error("the original content was modified; it is written back to its file")
	}
}

// TestHTTreeAudioPrefixWithoutPlaceholderMessages checks the audio prefix of
// genealogy files: the tree page placeholders must not add their messages,
// while a class text with the same tag still gets the message.
func TestHTTreeAudioPrefixWithoutPlaceholderMessages(t *testing.T) {
	old := commonKeywords[84]
	commonKeywords[84] = "<i>For a better view, click on the figure to enlarge it.</i>"
	t.Cleanup(func() { commonKeywords[84] = old })

	content := []ClassTemplateContent{{ID: "common_prerequisites", Text: []HTText{{
		Text:   `<p><span id="htZoomImageMsg"></span></p><p><h3>Prerequisites</h3>The study of genealogy.</p>`,
		Format: "html",
	}}}}

	prefix := htLoopThroughContentFiles("", htContentWithoutPlaceholderTags(content), "en-US")
	if strings.Contains(prefix, "click on the figure") {
		t.Errorf("genealogy prefix contains the zoom message:\n%s", prefix)
	}
	if !strings.Contains(prefix, "The study of genealogy") {
		t.Errorf("genealogy prefix lost its text:\n%s", prefix)
	}

	classText := htLoopThroughContentFiles("", content, "en-US")
	if !strings.Contains(classText, "click on the figure") {
		t.Errorf("a text with the tag no longer gets the message:\n%s", classText)
	}
}

func TestHtHTML2TextTableCellDots(t *testing.T) {
	for _, tt := range []struct {
		name string
		html string
		want string
	}{
		{"cells", `<table><tr><th>Period</th><th>Surname</th></tr><tr><td>531 - 711</td><td>No</td> <td><b>Yes</b></td></tr></table>`, "Period. Surname\n\n531 - 711. No. Yes"},
		{"existing punctuation", `<table><tr><td>500 B.E.C.</td><td>?</td><td>?</td><td>Why?</td><td>End.</td></tr></table>`, "500 B.E.C. ? ? Why? End."},
		{"before unknown", `<table><tr><td>Text</td><td>?</td></tr></table>`, "Text. ?"},
		{"expression", `<table><tr><td>2</td><td>+</td><td>3</td><td>=</td><td>5</td></tr></table>`, "2 + 3 = 5"},
		{"empty cell", `<table><tr><td></td><td>One</td><td></td></tr></table>`, "One."},
	} {
		got, err := htHTML2Text(tt.html, "en-US")
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
