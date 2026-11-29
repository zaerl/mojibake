// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

// The Unicode conformance tests: normalization (UAX #15), segmentation (UAX #29), line breaking
// (UAX #14), bidirectional text (UAX #9), collation (UTS #10), and IDNA (UTS #46). They read the
// files that `make test-data` downloads into unicode-data/, and are skipped when those are
// missing. Set MJB_TEST_SOURCE_DIR to read them from another checkout.

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type dataLine struct {
	text   string
	number int
}

// dataLines returns the lines of a test file without comments, skipping the test when the file is
// missing.
func dataLines(t *testing.T, path string) []dataLine {
	t.Helper()

	root := os.Getenv("MJB_TEST_SOURCE_DIR")

	if root == "" {
		root = "../.."
	}

	file, err := os.Open(filepath.Join(root, "unicode-data", path))

	if errors.Is(err, os.ErrNotExist) {
		t.Skipf("%s is missing; run `make test-data`", path)
	} else if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	var lines []dataLine
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 1<<20)

	for number := 1; scanner.Scan(); number++ {
		line, _, _ := strings.Cut(scanner.Text(), "#")

		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "@") {
			lines = append(lines, dataLine{line, number})
		}
	}

	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	return lines
}

// hexString decodes "0041 0308" into a string. ok is false when it holds a surrogate, which
// UTF-8 cannot hold.
func hexString(field string) (string, bool) {
	var builder strings.Builder

	for _, value := range strings.Fields(field) {
		codepoint, err := strconv.ParseUint(value, 16, 32)

		if err != nil || (codepoint >= 0xD800 && codepoint <= 0xDFFF) {
			return "", false
		}

		builder.WriteRune(rune(codepoint))
	}

	return builder.String(), true
}

// failures stops a test after too many errors, so that a regression stays readable.
func failures(t *testing.T, count *int) {
	t.Helper()

	if *count++; *count >= 20 {
		t.Fatal("too many failures")
	}
}

func TestNormalizationConformance(t *testing.T) {
	failed := 0

	for _, line := range dataLines(t, "UCD/NormalizationTest.txt") {
		fields := strings.Split(line.text, ";")
		var c [5]string

		for i := range c {
			c[i], _ = hexString(fields[i])
		}

		expectations := []struct {
			form     Form
			sources  []string
			expected string
		}{
			{NFC, []string{c[0], c[1], c[2]}, c[1]},
			{NFC, []string{c[3], c[4]}, c[3]},
			{NFD, []string{c[0], c[1], c[2]}, c[2]},
			{NFD, []string{c[3], c[4]}, c[4]},
			{NFKC, c[:], c[3]},
			{NFKD, c[:], c[4]},
		}

		for _, expectation := range expectations {
			for _, source := range expectation.sources {
				got, err := Normalize(source, expectation.form)

				if err != nil || got != expectation.expected {
					t.Errorf("line %d: %s(%+q) = %+q, %v, want %+q", line.number,
						expectation.form, source, got, err, expectation.expected)
					failures(t, &failed)
				}
			}

			if ok, err := IsNormalized(expectation.expected, expectation.form); err != nil || !ok {
				t.Errorf("line %d: IsNormalized(%+q, %s) = %v, %v", line.number,
					expectation.expected, expectation.form, ok, err)
				failures(t, &failed)
			}
		}
	}
}

// breakLine parses a break test line such as "÷ 0041 × 0308 ÷" into the string and the byte
// offsets of its breaks, without the one at the start.
func breakLine(line string) (string, []int, bool) {
	var builder strings.Builder
	var breaks []int

	for _, field := range strings.Fields(line) {
		switch field {
		case "÷":
			if builder.Len() > 0 {
				breaks = append(breaks, builder.Len())
			}
		case "×":
		default:
			value, ok := hexString(field)

			if !ok {
				return "", nil, false
			}

			builder.WriteString(value)
		}
	}

	return builder.String(), breaks, true
}

func TestSegmentationConformance(t *testing.T) {
	for _, test := range []struct {
		file     string
		segments func(string) []string
	}{
		{"GraphemeBreakTest.txt", func(s string) []string { return slices.Collect(Graphemes(s)) }},
		{"WordBreakTest.txt", func(s string) []string { return slices.Collect(Words(s)) }},
		{"SentenceBreakTest.txt", func(s string) []string { return slices.Collect(Sentences(s)) }},
	} {
		t.Run(test.file, func(t *testing.T) {
			failed := 0

			for _, line := range dataLines(t, "UCD/auxiliary/"+test.file) {
				text, expected, ok := breakLine(line.text)

				if !ok {
					continue
				}

				segments := test.segments(text)
				var offsets []int
				offset := 0

				for _, segment := range segments {
					offset += len(segment)
					offsets = append(offsets, offset)
				}

				if !slices.Equal(offsets, expected) || strings.Join(segments, "") != text {
					t.Errorf("line %d: %s: got %+q", line.number, line.text, segments)
					failures(t, &failed)
				}
			}
		})
	}
}

func TestLineBreakConformance(t *testing.T) {
	failed := 0

	for _, line := range dataLines(t, "UCD/auxiliary/LineBreakTest.txt") {
		text, expected, ok := breakLine(line.text)

		if !ok {
			continue
		}

		var offsets []int

		for lineBreak := range LineBreaks(text) {
			offsets = append(offsets, lineBreak.Offset)
		}

		if !slices.Equal(offsets, expected) {
			t.Errorf("line %d: %s: got %v", line.number, line.text, offsets)
			failures(t, &failed)
		}
	}
}

// BidiCharacterTest.txt: codepoints; paragraph direction (0 LTR, 1 RTL, 2 auto); resolved
// paragraph level; resolved levels, with x for the characters that rule X9 removes; the visual
// order of the characters that are left, as indexes into the codepoints.
func TestBidiConformance(t *testing.T) {
	failed := 0
	count := 0

	for _, line := range dataLines(t, "UCD/BidiCharacterTest.txt") {
		fields := strings.Split(line.text, ";")

		if len(fields) != 5 {
			continue
		}

		text, ok := hexString(fields[0])

		if !ok {
			continue
		}

		count++
		direction := []Direction{LeftToRight, RightToLeft, DirectionAuto}[fields[1][0]-'0']
		paragraph, err := NewParagraph(text, direction)

		if err != nil {
			t.Errorf("line %d: %v", line.number, err)
			failures(t, &failed)
			continue
		}

		// The codepoint index of each character of the paragraph, and the expected levels.
		var kept []int
		var levels []uint8

		for index, level := range strings.Fields(fields[3]) {
			if level != "x" {
				value, _ := strconv.Atoi(level)
				kept = append(kept, index)
				levels = append(levels, uint8(value))
			}
		}

		var expectedOrder []int

		for _, value := range strings.Fields(fields[4]) {
			index, _ := strconv.Atoi(value)
			expectedOrder = append(expectedOrder, index)
		}

		order, err := paragraph.ReorderLine(0, paragraph.Len())
		var visual []int

		for _, index := range order {
			visual = append(visual, kept[index])
		}

		level, _ := strconv.Atoi(fields[2])

		if err != nil || int(paragraph.Level()) != level ||
			!slices.Equal(paragraph.Levels(), levels) || !slices.Equal(visual, expectedOrder) {
			t.Errorf("line %d: level %d, levels %v, order %v, %v", line.number,
				paragraph.Level(), paragraph.Levels(), visual, err)
			failures(t, &failed)
		}
	}

	if count < 90_000 {
		t.Errorf("only %d test cases", count)
	}
}

// collationString decodes a CollationTest line such as "0009 0021;". Like the C tests, it drops
// U+0000 and skips lines with surrogates, which CollationTest.html allows.
func collationString(line string) (string, bool) {
	field, _, _ := strings.Cut(line, ";")
	text, ok := hexString(field)

	return strings.ReplaceAll(text, "\x00", ""), ok && text != ""
}

// shiftedTestWeights adapts a SHIFTED sort key to the Unicode 18 conformance data, which resets
// the level-4 weights of variable elements to zero while keeping the FFFF weights of the other
// elements. Like the C tests, drop the level-4 weights other than 0 and FFFF before comparing;
// the library itself implements the full UCA level 4.
func shiftedTestWeights(key []byte) []byte {
	var result []byte
	separators := 0

	for i := 0; i+1 < len(key); i += 2 {
		weight := uint16(key[i])<<8 | uint16(key[i+1])

		if weight == 0 {
			separators++
		}

		if separators >= 3 && weight != 0 && weight != 0xFFFF {
			continue
		}

		result = append(result, key[i], key[i+1])
	}

	return result
}

func TestCollationConformance(t *testing.T) {
	if _, err := Collate("a", "b"); errors.Is(err, ErrFeatureNotEnabled) {
		t.Skip("collation not enabled")
	}

	for _, test := range []struct {
		file     string
		collator Collator
		adapt    func([]byte) []byte
	}{
		{"CollationTest_NON_IGNORABLE.txt", Collator{Tertiary, NonIgnorable}, nil},
		{"CollationTest_SHIFTED.txt", Collator{Quaternary, Shifted}, shiftedTestWeights},
	} {
		t.Run(test.file, func(t *testing.T) {
			failed := 0
			var previous []byte

			for _, line := range dataLines(t, "collation/CollationTest/"+test.file) {
				text, ok := collationString(line.text)

				if !ok {
					continue
				}

				key, err := test.collator.SortKey(text)

				if err != nil {
					t.Fatalf("line %d: %v", line.number, err)
				}

				if test.adapt != nil {
					key = test.adapt(key)
				}

				if previous != nil && bytes.Compare(previous, key) > 0 {
					t.Errorf("line %d sorts before the line above it", line.number)
					failures(t, &failed)
				}

				previous = key
			}
		})
	}
}

var idnaEscape = regexp.MustCompile(`\\u([0-9A-Fa-f]{4})|\\x\{([0-9A-Fa-f]+)\}`)

// idnaField decodes a field with \uXXXX and \x{X} escapes. ok is false for a surrogate.
func idnaField(field string) (string, bool) {
	if field == `""` {
		return "", true
	}

	ok := true
	result := idnaEscape.ReplaceAllStringFunc(field, func(escape string) string {
		match := idnaEscape.FindStringSubmatch(escape)
		codepoint, _ := strconv.ParseUint(match[1]+match[2], 16, 32)

		if codepoint >= 0xD800 && codepoint <= 0xDFFF {
			ok = false
		}

		return string(rune(codepoint))
	})

	return result, ok
}

// IdnaTestV2.txt: source; toUnicode; toUnicodeStatus; toAsciiN; toAsciiNStatus; toAsciiT;
// toAsciiTStatus. An empty toUnicode is the source, an empty toAsciiN is toUnicode, and an empty
// toAsciiNStatus is toUnicodeStatus.
func TestIDNAConformance(t *testing.T) {
	if _, _, err := IDNAToASCII("a"); errors.Is(err, ErrFeatureNotEnabled) {
		t.Skip("IDNA not enabled")
	}

	failed := 0
	skipped := 0

	for _, line := range dataLines(t, "idna/IdnaTestV2.txt") {
		fields := strings.Split(line.text, ";")

		if len(fields) < 7 {
			continue
		}

		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}

		source, sourceOK := idnaField(fields[0])
		unicode, unicodeOK := source, true
		ascii, asciiOK := "", true

		if fields[1] != "" {
			unicode, unicodeOK = idnaField(fields[1])
		}

		ascii = unicode

		if fields[3] != "" {
			ascii, asciiOK = idnaField(fields[3])
		}

		if !sourceOK || !unicodeOK || !asciiOK {
			skipped++
			continue
		}

		unicodeError := fields[2] != "" && fields[2] != "[]"
		asciiError := unicodeError

		if fields[4] != "" {
			asciiError = fields[4] != "[]"
		}

		for _, check := range []struct {
			name          string
			convert       func(string) (string, IDNAErrors, error)
			expected      string
			expectedError bool
		}{
			{"ToUnicode", IDNAToUnicode, unicode, unicodeError},
			{"ToASCII", IDNAToASCII, ascii, asciiError},
		} {
			converted, idnaErrors, err := check.convert(source)

			if err != nil || converted != check.expected || (idnaErrors != 0) != check.expectedError {
				t.Errorf("line %d: %s(%+q) = %+q, %s, %v, want %+q", line.number, check.name,
					source, converted, idnaErrors, err, check.expected)
				failures(t, &failed)
			}
		}
	}

	// The two cases with surrogates, which UTF-8 cannot hold.
	if skipped != 2 {
		t.Errorf("skipped %d cases, want 2", skipped)
	}
}
