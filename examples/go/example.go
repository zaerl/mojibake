// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

// This is a simple Go example of how to use the Mojibake library through the Go package in
// src/go. Run `make example-go` from the examples directory, or `go run .` from examples/go.
//
// An application depends on the published module instead:
//
//	go get github.com/zaerl/mojibake/src/go
package main

import (
	"errors"
	"fmt"
	"strings"

	mojibake "github.com/zaerl/mojibake/src/go"
)

// printBytes prints the bytes of a string: printable ASCII as is, everything else as <XX>.
func printBytes(s string) {
	var builder strings.Builder

	for i := 0; i < len(s); i++ {
		if s[i] >= 0x21 && s[i] <= 0x7e {
			builder.WriteByte(s[i])
		} else {
			fmt.Fprintf(&builder, "<%02X>", s[i])
		}
	}

	fmt.Println(builder.String())
}

func main() {
	input := "Café"

	// Normalize example: in NFC e + ◌́ -> é (U+00E9)
	normalized, err := mojibake.Normalize(input, mojibake.NFC)

	if err != nil {
		panic(err)
	}

	// Cafe + ◌́ (U+0301, COMBINING ACUTE ACCENT) -> Café
	printBytes(input)

	// Caf + é (U+00E9, LATIN SMALL LETTER E WITH ACUTE) -> Café
	printBytes(normalized)

	text := "文字化け"

	// Length example: len counts bytes, GraphemeCount counts user-perceived characters
	fmt.Printf("%q encoded in UTF-8 is %d bytes long, %d graphemes long, and %d terminal "+
		"columns wide\n", text, len(text), mojibake.GraphemeCount(text),
		mojibake.TerminalWidth(text, mojibake.WidthNarrow))

	// NFKC casefold example: in NFKC casefold, ß -> ss
	folded, _ := mojibake.NFKCCasefold("Straße")
	fmt.Println("Straße ->", folded)

	// Locale-aware casing: Turkish has a dotted capital I
	turkish, _ := mojibake.ParseLocale("tr")
	upper, _ := mojibake.ToUpper("istanbul", turkish)
	fmt.Println("istanbul ->", upper)

	// Character data. The name is empty when the library is built with -tags mojibake_no_names.
	name := mojibake.Name(0x1F600)

	if name == "" {
		name = "unnamed"
	}

	fmt.Println("U+1F600 is", name)

	// Bidirectional text: the visual order of mixed left-to-right and right-to-left text
	paragraph, _ := mojibake.NewParagraph("abc אבג", mojibake.DirectionAuto)
	visual, _ := paragraph.Visual(0, paragraph.Len())
	fmt.Println("abc אבג in visual order is", visual)

	// Collation is left out by -tags mojibake_no_collation
	words := []string{"zebra", "éclair", "Apple", "apple"}

	if err := mojibake.DefaultCollator.Sort(words); err == nil {
		fmt.Println("Sorted:", strings.Join(words, ", "))
	} else if !errors.Is(err, mojibake.ErrFeatureNotEnabled) {
		panic(err)
	}
}
