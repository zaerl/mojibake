// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

//go:build !mojibake_no_names && !mojibake_no_collation && !mojibake_no_idna && !mojibake_no_security

package mojibake_test

import (
	"errors"
	"fmt"
	"slices"

	mojibake "github.com/zaerl/mojibake/src/go"
)

func Example() {
	nfc, _ := mojibake.Normalize("é", mojibake.NFC)
	turkish, _ := mojibake.ParseLocale("tr")
	upper, _ := mojibake.ToUpper("istanbul", turkish)
	equal, _ := mojibake.CaselessEqual("Straße", "STRASSE", mojibake.CaselessCanonical)
	ascii, _, _ := mojibake.IDNAToASCII("bücher.de")

	fmt.Printf("%q\n", nfc)
	fmt.Println(upper)
	fmt.Println(equal)
	fmt.Println(mojibake.GraphemeCount("👨‍👩‍👧é"))
	fmt.Println(mojibake.TruncateToWidth("日本語", mojibake.WidthNarrow, 5))
	fmt.Println(ascii)
	// Output:
	// "é"
	// İSTANBUL
	// true
	// 2
	// 日本
	// xn--bcher-kva.de
}

func ExampleNormalize() {
	for _, form := range []mojibake.Form{mojibake.NFC, mojibake.NFD, mojibake.NFKC, mojibake.NFKD} {
		normalized, _ := mojibake.Normalize("\ufb01\u00e9", form)
		fmt.Printf("%s %U\n", form, []rune(normalized))
	}
	// Output:
	// NFC [U+FB01 U+00E9]
	// NFD [U+FB01 U+0065 U+0301]
	// NFKC [U+0066 U+0069 U+00E9]
	// NFKD [U+0066 U+0069 U+0065 U+0301]
}

func ExampleToTitle() {
	title, _ := mojibake.ToTitle("hello wORLD", mojibake.LocaleRoot)
	fmt.Println(title)
	// Output: Hello World
}

func ExampleGraphemes() {
	for grapheme := range mojibake.Graphemes("e\u0301\U0001F1EE\U0001F1F9!") {
		fmt.Printf("%U\n", []rune(grapheme))
	}
	// Output:
	// [U+0065 U+0301]
	// [U+1F1EE U+1F1F9]
	// [U+0021]
}

func ExampleWords() {
	fmt.Printf("%q\n", slices.Collect(mojibake.Words("Hello, world")))
	// Output: ["Hello" "," " " "world"]
}

func ExampleLineBreaks() {
	for line := range mojibake.LineBreaks("Hello world\nBye") {
		fmt.Println(line.Offset, line.Mandatory)
	}
	// Output:
	// 6 false
	// 12 true
	// 15 true
}

func ExampleCharacterOf() {
	character, _ := mojibake.CharacterOf('é')
	block, _ := mojibake.BlockOf('é')

	fmt.Println(character.Name)
	fmt.Println(character.Category, character.Category.Abbreviation())
	fmt.Println(block.Name)
	fmt.Println(mojibake.ScriptOf('é'))
	// Output:
	// LATIN SMALL LETTER E WITH ACUTE
	// Lowercase_Letter Ll
	// Latin-1 Supplement
	// Latn
}

func ExampleNumericValueOf() {
	value, _ := mojibake.NumericValueOf('½')
	fmt.Println(value, value.Float64())
	// Output: 1/2 0.5
}

func ExampleDecode() {
	text, _ := mojibake.Decode([]byte("a\x00\x00\xd8"), mojibake.UTF16LE, mojibake.MalformedReplace)
	fmt.Printf("%U\n", []rune(text))

	_, err := mojibake.Decode([]byte("a\xff"), mojibake.UTF8, mojibake.MalformedStop)
	var malformed *mojibake.MalformedInputError

	if errors.As(err, &malformed) {
		fmt.Println(malformed.Offset, malformed.Length, errors.Is(err, mojibake.ErrMalformedInput))
	}
	// Output:
	// [U+0061 U+FFFD]
	// 1 1 true
}

func ExampleNewParagraph() {
	paragraph, _ := mojibake.NewParagraph("abc אבג", mojibake.DirectionAuto)
	visual, _ := paragraph.Visual(0, paragraph.Len())

	fmt.Println(paragraph.Direction())
	fmt.Println(visual)
	// Output:
	// LTR
	// abc גבא
}

func ExampleCollator_Sort() {
	words := []string{"peach", "Péché", "péché", "pêche", "pecher"}
	_ = mojibake.DefaultCollator.Sort(words)
	fmt.Println(words)
	// Output: [peach péché Péché pêche pecher]
}

func ExampleIsConfusable() {
	confusable, _ := mojibake.IsConfusable("paypal", "pаypal")
	fmt.Println(confusable)
	// Output: true
}

func ExampleResolvedScripts() {
	_, kind, _ := mojibake.ResolvedScripts("Сirclе")
	fmt.Println(kind == mojibake.ScriptSetEmpty)
	// Output: true
}

func ExampleParseLanguageTag() {
	tag, _ := mojibake.ParseLanguageTag("sr-Latn-RS-u-ca-gregory")
	calendar, _ := tag.Extension('u')

	fmt.Println(tag.Language, tag.Script, tag.Region, calendar)
	// Output: sr Latn RS ca-gregory
}

func ExampleFilter() {
	filtered, _ := mojibake.Filter("Hello \t  world ٤٢", mojibake.FilterCollapseSpaces|mojibake.FilterNumeric)
	fmt.Printf("%q\n", filtered)
	// Output: "Hello world 42"
}

func ExampleEmojiSequenceOf() {
	sequence, _ := mojibake.EmojiSequenceOf("👨‍👩‍👧")
	fmt.Println(sequence.Type, sequence.Qualification, sequence.Codepoints)
	// Output: zwj fully-qualified 5
}

func ExampleHangulDecompose() {
	leading, vowel, trailing, _ := mojibake.HangulDecompose('한')
	fmt.Printf("%U %U %U %s\n", leading, vowel, trailing, mojibake.HangulSyllableName('한'))
	// Output: U+1112 U+1161 U+11AB HANGUL SYLLABLE HAN
}
