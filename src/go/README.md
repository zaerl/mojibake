# Mojibake for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/zaerl/mojibake/src/go.svg)](https://pkg.go.dev/github.com/zaerl/mojibake/src/go)
[![Go](https://img.shields.io/badge/go-1.23%2B-blue.svg?maxAge=3600)](https://github.com/zaerl/mojibake)

Unicode text processing for Go: normalization, locale-aware casing, grapheme, word, sentence, and
line segmentation, bidirectional text, collation, IDNA, confusable detection, and the full Unicode
Character Database. It passes the official Unicode conformance tests.

It wraps [Mojibake](https://github.com/zaerl/mojibake), a self-contained Unicode library written in
C11 with no dependencies. cgo compiles the C sources together with the package, so all you need is
Go 1.23 or newer and a C compiler: no system library, no `pkg-config`, and no data files to ship.

```sh
go get github.com/zaerl/mojibake/src/go
```

The import path ends in `src/go`, but the package is named `mojibake`:

```go
import mojibake "github.com/zaerl/mojibake/src/go"

nfc, _ := mojibake.Normalize("é", mojibake.NFC)             // "é"
turkish, _ := mojibake.ParseLocale("tr")
upper, _ := mojibake.ToUpper("istanbul", turkish)                  // "İSTANBUL"
same, _ := mojibake.CaselessEqual("Straße", "STRASSE", mojibake.CaselessCanonical) // true
count := mojibake.GraphemeCount("👨‍👩‍👧é")                              // 2
short := mojibake.TruncateToWidth("日本語", mojibake.WidthNarrow, 5) // "日本"
half, _ := mojibake.NumericValueOf('½')                            // 1/2
ascii, _, _ := mojibake.IDNAToASCII("bücher.de")                   // "xn--bcher-kva.de"

for word := range mojibake.Words("Hello, world") {
	fmt.Printf("%q ", word) // "Hello" "," " " "world"
}

paragraph, _ := mojibake.NewParagraph("abc אבג", mojibake.DirectionAuto)
visual, _ := paragraph.Visual(0, paragraph.Len()) // "abc גבא"
```

## What it adds to the standard library

`unicode`, `unicode/utf8`, `unicode/utf16`, and `strings` give Go code points, simple case
mappings, and categories. This package adds what they leave out, and what `golang.org/x/text`
covers only in part:

| Area | API |
| --- | --- |
| Normalization (UAX #15) | `Normalize`, `IsNormalized`, `QuickCheck`, `NFKCCasefold` |
| Locale casing, titlecase, folding | `ToUpper`, `ToLower`, `ToTitle` with a `Locale`, `Casefold`, `CasefoldSimple` |
| Caseless matching (D144-D147) | `CaselessEqual` with a `CaselessMode` |
| BCP 47 language tags (RFC 5646) | `ParseLanguageTag`, `ParseLocale` |
| Segmentation (UAX #29, UAX #14) | `Graphemes`, `Words`, `Sentences`, `LineBreaks` (iterators), counts, `GraphemePrefix`, `WordPrefix` |
| Terminal width (UAX #11) | `TerminalWidth`, `TruncateToWidth` |
| Encodings and malformed input | `Decode`, `Encode`, `Convert`, `Validate`, `CodepointCount`, `DetectEncoding` |
| Bidirectional text (UAX #9) | `NewParagraph`, `Paragraph.{Levels, Chars, ReorderLine, Runs, Visual}` |
| `UnicodeData.txt` record | `CharacterOf` → `Character`, `Name`, `CategoryOf`, `NumericValueOf` |
| Scripts, blocks, planes | `ScriptOf`, `ScriptExtensions`, `ScriptByCode`, `BlockOf`, `PlaneOf` |
| Any binary or enumerated property | `Properties`, `PropertyByName`, `HasProperty`, `PropertyValue` |
| Text filters | `Filter` with `FilterNormalize`, `FilterCollapseSpaces`, `FilterNumeric`, ... |
| Identifiers (UAX #31) | `IsIdentifier`, `IsIDStart`, `IsXIDContinue`, `IsPatternSyntax`, ... |
| Emoji (UTS #51) | `EmojiPropertiesOf`, `EmojiSequenceOf`, `IsEmojiSequence`, `IsRGIEmoji` |
| Collation (UTS #10) | `Collate`, `Collator.{Compare, SortKey, Sort}` |
| IDNA (UTS #46) | `IDNAToASCII`, `IDNAToUnicode`, `IDNAErrors` flags |
| Confusables and script sets (UTS #39) | `ConfusableSkeleton`, `IsConfusable`, `ResolvedScripts` |
| Hangul (Unicode 3.12) | `HangulCompose`, `HangulDecompose`, `HangulSyllableName`, ... |

## Design

- **Strings.** Go strings may hold any bytes. Functions that take a string decode it as UTF-8 and
  replace each maximal ill-formed subsequence with U+FFFD, as a `range` loop does, so their output
  is always valid UTF-8. To reject ill-formed input, call `Validate`, or `Decode` with
  `MalformedStop`, which returns a `*MalformedInputError` with the byte offset, length, and reason.
  Embedded NUL bytes are ordinary characters.
- **No needless copies.** When the C library reports that the input is already in the requested
  form, `Normalize`, `Filter`, the casing functions, and the other transforms return the input
  string itself. Segment iterators yield substrings of the input.
- **Errors.** Library statuses are a `Status` type that implements `error`, with sentinel values
  such as `ErrInvalidArgument` and `ErrFeatureNotEnabled` for `errors.Is`. Functions that can only
  fail by running out of memory, such as `GraphemeCount` and `TerminalWidth`, return plain values
  and panic in that case, as Go does for its own allocations.
- **Explicit locale.** Casing takes a `Locale` argument; the zero value `LocaleRoot` applies the
  default rules. The package never touches the C library's process-global casing locale.
- **cgo pointer rules.** Go memory is only ever passed to C for the duration of a call: strings and
  byte slices go in as a pointer and a length, and the `mjb_text` that points at them is built on
  the C side in `shim.h`. Owned C results are copied into Go memory and freed at once, and a
  resolved bidi paragraph is copied out of C before `mjb_bidi_paragraph_free`, so nothing needs a
  finalizer or a `Close`. The test suite passes with `GOEXPERIMENT=cgocheck2` and `-race`.
- **Concurrency.** Every function is safe for concurrent use. A `Paragraph` is immutable after
  `NewParagraph`.

## Optional features

Character names, collation, IDNA, and the UTS #39 security data are compiled in by default. Build
tags leave them out and map to the C `MJB_FEATURE_*` options:

| Tag | Leaves out |
| --- | --- |
| `mojibake_no_names` | character names: `Character.Name` and `Name` return a placeholder such as `Codepoint U+00E9`, as in C++ and Rust |
| `mojibake_no_collation` | DUCET collation: `Collate` and `Collator` return `ErrFeatureNotEnabled` |
| `mojibake_no_idna` | UTS #46: `IDNAToASCII` and `IDNAToUnicode` return `ErrFeatureNotEnabled` |
| `mojibake_no_security` | UTS #39: `ConfusableSkeleton`, `IsConfusable`, and `ResolvedScripts` return `ErrFeatureNotEnabled` |

```sh
go build -tags mojibake_no_names,mojibake_no_collation ./...
```

`HangulSyllableName` derives syllable names arithmetically, so it works without the name data.

## Building

The package needs cgo, so `CGO_ENABLED=1` (the default for native builds) and a C11 compiler: GCC,
Clang, or, on Windows, MinGW-w64 GCC, because cgo does not support MSVC. CI tests Windows with the
UCRT64 GCC of MSYS2. Cross-compiling needs a C cross compiler in `CC`. The whole library is
compiled as one translation unit, `mojibake.c`, which includes the sources in `src/`.

The module is the repository root, `github.com/zaerl/mojibake`, so `go get` fetches the C sources
with the package. For the same reason `go mod vendor` cannot vendor the package: it copies only the
package directory, not the C sources one level up. Use the module cache, or a `replace` directive
that points at a checkout.

## Testing

From the repository root:

```sh
make test-go
```

This checks `gofmt`, runs `go vet`, and runs the tests and examples with all optional features on
and with all of them off, compiling the C sources with `-Wall -Werror` (`GO_CFLAGS`). The tests
include the Unicode conformance files for normalization, grapheme, word, sentence, and line
breaking, bidi (`BidiCharacterTest.txt`), collation, and IDNA. They read `unicode-data/`, which
`make test-data` downloads, and are skipped when the files are missing; set
`MJB_TEST_SOURCE_DIR` to read them from another checkout. Inside `src/go`, plain `go test` works
too.
