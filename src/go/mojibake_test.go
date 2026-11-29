// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

import (
	"bytes"
	"errors"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// requireFeature skips a test when the library is built without a feature, after checking that
// the feature's API reports ErrFeatureNotEnabled.
func requireFeature(t *testing.T, err error) {
	t.Helper()

	if errors.Is(err, ErrFeatureNotEnabled) {
		t.Skip("feature not enabled")
	}
}

func namesEnabled() bool {
	return Name('A') == "LATIN CAPITAL LETTER A"
}

func TestUnitySources(t *testing.T) {
	cmake, err := os.ReadFile("../CMakeLists.txt")

	if err != nil {
		t.Fatal(err)
	}

	unity, err := os.ReadFile("mojibake.c")

	if err != nil {
		t.Fatal(err)
	}

	block := regexp.MustCompile(`(?s)set\(SOURCES(.*?)\)`).FindSubmatch(cmake)

	if block == nil {
		t.Fatal("no SOURCES block in src/CMakeLists.txt")
	}

	var want []string

	for _, name := range strings.Fields(string(block[1])) {
		if strings.HasSuffix(name, ".c") {
			want = append(want, name)
		}
	}

	var got []string

	for _, match := range regexp.MustCompile(`#include "\.\./([^"]+\.c)"`).FindAllSubmatch(unity,
		-1) {
		got = append(got, string(match[1]))
	}

	slices.Sort(want)
	slices.Sort(got)

	if !slices.Equal(got, want) {
		t.Errorf("src/go/mojibake.c includes %v, src/CMakeLists.txt lists %v", got, want)
	}
}

func TestVersion(t *testing.T) {
	version, err := os.ReadFile("../../VERSION")

	if err != nil {
		t.Fatal(err)
	}

	if got, want := Version(), strings.TrimSpace(string(version)); got != want {
		t.Errorf("Version() = %q, want %q", got, want)
	}

	if !strings.HasPrefix(UnicodeVersion(), "18.") {
		t.Errorf("UnicodeVersion() = %q", UnicodeVersion())
	}

	if VersionNumber() == 0 {
		t.Error("VersionNumber() = 0")
	}
}

func TestStatusError(t *testing.T) {
	if ErrInvalidArgument.Error() == "" {
		t.Error("empty status message")
	}

	err := error(&MalformedInputError{Offset: 3})

	if !errors.Is(err, ErrMalformedInput) || errors.Is(err, ErrInvalidArgument) {
		t.Error("MalformedInputError does not match ErrMalformedInput only")
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		input string
		form  Form
		want  string
	}{
		{"é", NFC, "é"},
		{"é", NFD, "é"},
		{"ﬁ", NFKC, "fi"},
		{"ẛ̣", NFKD, "ṩ"},
		{"", NFC, ""},
		{"abc", NFD, "abc"},
		// Ill-formed UTF-8 becomes U+FFFD.
		{"a\xffb", NFC, "a�b"},
		// Embedded NUL is kept.
		{"a\x00é", NFC, "a\x00é"},
	}

	for _, test := range tests {
		got, err := Normalize(test.input, test.form)

		if err != nil || got != test.want {
			t.Errorf("Normalize(%+q, %s) = %+q, %v, want %+q", test.input, test.form, got, err,
				test.want)
		}
	}

	for _, test := range []struct {
		input string
		form  Form
		want  bool
	}{
		{"é", NFC, true},
		{"é", NFC, false},
		{"é", NFD, true},
		{"ﬁ", NFKC, false},
		{"á", NFC, false}, // Maybe: the quick check cannot tell.
		{"", NFD, true},
	} {
		if got, err := IsNormalized(test.input, test.form); err != nil || got != test.want {
			t.Errorf("IsNormalized(%+q, %s) = %v, %v", test.input, test.form, got, err)
		}
	}

	if answer, _ := QuickCheck("á", NFC); answer != QuickCheckMaybe {
		t.Errorf("QuickCheck = %s, want Maybe", answer)
	}

	if got, _ := NFKCCasefold("ＡＢＣ ß"); got != "abc ss" {
		t.Errorf("NFKCCasefold = %q", got)
	}
}

func TestCase(t *testing.T) {
	turkish, err := ParseLocale("tr-TR")

	if err != nil || turkish.Code() != "tr" || turkish.String() != "tr" {
		t.Fatalf("ParseLocale(tr-TR) = %v, %v", turkish, err)
	}

	if english, err := ParseLocale("en-US"); err != nil || english.Code() != "en" {
		t.Errorf("ParseLocale(en-US) = %v, %v", english, err)
	}

	if root, err := ParseLocale("qaa"); err != nil || root != LocaleRoot ||
		root.String() != "und" {
		t.Errorf("ParseLocale(qaa) = %v, %v", root, err)
	}

	if _, err := ParseLocale("not a tag"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("ParseLocale(ill-formed) error = %v", err)
	}

	tests := []struct {
		function func(string, Locale) (string, error)
		input    string
		locale   Locale
		want     string
	}{
		{ToUpper, "straße", LocaleRoot, "STRASSE"},
		{ToUpper, "istanbul", turkish, "İSTANBUL"},
		{ToLower, "ΟΔΟΣ", LocaleRoot, "οδος"},
		{ToLower, "İ", turkish, "i"},
		{ToTitle, "hello wORLD", LocaleRoot, "Hello World"},
	}

	for _, test := range tests {
		if got, err := test.function(test.input, test.locale); err != nil || got != test.want {
			t.Errorf("%q: got %q, %v, want %q", test.input, got, err, test.want)
		}
	}

	if got, _ := Casefold("Straße"); got != "strasse" {
		t.Errorf("Casefold = %q", got)
	}

	if got, _ := CasefoldSimple("Straße"); got != "straße" {
		t.Errorf("CasefoldSimple = %q", got)
	}

	for _, test := range []struct {
		a, b string
		mode CaselessMode
		want bool
	}{
		{"Straße", "STRASSE", CaselessCanonical, true},
		{"é", "É", CaselessCanonical, true},
		{"é", "É", CaselessUnnormalized, false},
		{"ﬁ", "FI", CaselessCompatibility, true},
		{"abc", "abd", CaselessIdentifier, false},
	} {
		if got, err := CaselessEqual(test.a, test.b, test.mode); err != nil || got != test.want {
			t.Errorf("CaselessEqual(%q, %q, %d) = %v, %v", test.a, test.b, test.mode, got, err)
		}
	}
}

func TestBorrowedOutput(t *testing.T) {
	input := strings.Repeat("already normalized ", 4)

	got, err := Normalize(input, NFC)

	if err != nil || got != input || (len(got) > 0 && &[]byte(got)[0] == nil) {
		t.Fatalf("Normalize = %q, %v", got, err)
	}

	if filtered, _ := Filter(input, FilterNone); filtered != input {
		t.Errorf("Filter(FilterNone) = %q", filtered)
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		input string
		flags FilterFlags
		want  string
	}{
		{"a \t b", FilterCollapseSpaces, "a b"},
		{"a\tb", FilterSpaces, "a b"},
		{"a\x07b", FilterControls, "ab"},
		{"٤٢", FilterNumeric, "42"},
		{"é", FilterNormalize, "é"},
		{"a" + strings.Repeat("́", 8), FilterLimitCombining, "a" + strings.Repeat("́", 4)},
	}

	for _, test := range tests {
		if got, err := Filter(test.input, test.flags); err != nil || got != test.want {
			t.Errorf("Filter(%+q, %d) = %+q, %v, want %+q", test.input, test.flags, got, err,
				test.want)
		}
	}
}

func TestSegmentation(t *testing.T) {
	text := "Hello, world. How are you? 👨‍👩‍👧"

	if got := slices.Collect(Graphemes("é👨‍👩‍👧x")); !slices.Equal(got,
		[]string{"é", "👨‍👩‍👧", "x"}) {
		t.Errorf("Graphemes = %q", got)
	}

	if got := slices.Collect(Sentences(text)); !slices.Equal(got,
		[]string{"Hello, world. ", "How are you? ", "👨‍👩‍👧"}) {
		t.Errorf("Sentences = %q", got)
	}

	if got := strings.Join(slices.Collect(Words(text)), ""); got != text {
		t.Errorf("Words do not cover the text: %q", got)
	}

	for _, test := range []struct {
		name string
		got  int
		want int
	}{
		{"GraphemeCount", GraphemeCount("é👨‍👩‍👧x"), 3},
		{"WordCount", WordCount("Hello, world"), 2},
		{"SentenceCount", SentenceCount(text), 3},
		{"GraphemeCount empty", GraphemeCount(""), 0},
	} {
		if test.got != test.want {
			t.Errorf("%s = %d, want %d", test.name, test.got, test.want)
		}
	}

	if got := GraphemePrefix("ééé", 2); got != "éé" {
		t.Errorf("GraphemePrefix = %+q", got)
	}

	if got := WordPrefix("Hello, world", 2); got != "Hello," {
		t.Errorf("WordPrefix = %q", got)
	}

	if GraphemePrefix("abc", 0) != "" || GraphemePrefix("abc", 10) != "abc" {
		t.Error("GraphemePrefix bounds")
	}

	// Stopping early must not iterate further.
	for range Graphemes("abc") {
		break
	}

	if got := slices.Collect(Graphemes("")); len(got) != 0 {
		t.Errorf("Graphemes(\"\") = %q", got)
	}

	if got := slices.Collect(LineBreaks("a b\nc")); !slices.Equal(got,
		[]LineBreak{{2, false}, {4, true}, {5, true}}) {
		t.Errorf("LineBreaks = %v", got)
	}

	// Ill-formed UTF-8 is still split into pieces that cover the input.
	broken := "a\xff\xfeb"

	if got := strings.Join(slices.Collect(Graphemes(broken)), ""); got != broken {
		t.Errorf("Graphemes(ill-formed) = %+q", got)
	}
}

func TestWidth(t *testing.T) {
	for _, test := range []struct {
		input   string
		profile WidthProfile
		want    int
	}{
		{"日本", WidthNarrow, 4},
		{"abc", WidthNarrow, 3},
		{"👨‍👩‍👧", WidthNarrow, 2},
		{"±", WidthNarrow, 1},
		{"±", WidthEastAsian, 2},
		{"", WidthNarrow, 0},
	} {
		if got := TerminalWidth(test.input, test.profile); got != test.want {
			t.Errorf("TerminalWidth(%q, %d) = %d, want %d", test.input, test.profile, got,
				test.want)
		}
	}

	if got := TruncateToWidth("日本語", WidthNarrow, 5); got != "日本" {
		t.Errorf("TruncateToWidth = %q", got)
	}

	if got := TruncateToWidth("abc", WidthNarrow, 0); got != "" {
		t.Errorf("TruncateToWidth(0) = %q", got)
	}
}

func TestIdentifier(t *testing.T) {
	for _, test := range []struct {
		input   string
		profile IdentifierProfile
		want    bool
	}{
		{"hello_world", IdentifierDefault, true},
		{"1abc", IdentifierDefault, false},
		{"café", IdentifierNFKC, true},
		{"", IdentifierDefault, false},
	} {
		if got := IsIdentifier(test.input, test.profile); got != test.want {
			t.Errorf("IsIdentifier(%q) = %v", test.input, got)
		}
	}

	if !IsIDStart('a') || IsIDStart('1') || !IsIDContinue('1') || !IsXIDStart('a') ||
		!IsXIDContinue('_') || !IsPatternSyntax('+') || !IsPatternWhiteSpace(' ') {
		t.Error("identifier predicates")
	}
}

func TestLanguageTag(t *testing.T) {
	tag, err := ParseLanguageTag("zh-yue-Hant-HK-rozaj-biske-u-ca-gregory-t-ja-x-phonebk")

	if err != nil {
		t.Fatal(err)
	}

	if tag.Language != "zh" || !slices.Equal(tag.Extlangs, []string{"yue"}) ||
		tag.Script != "Hant" || tag.Region != "HK" ||
		!slices.Equal(tag.Variants, []string{"rozaj", "biske"}) ||
		!slices.Equal(tag.PrivateUse, []string{"phonebk"}) {
		t.Errorf("ParseLanguageTag = %+v", tag)
	}

	if !slices.Equal(tag.Extensions, []Extension{{'u', "ca-gregory"}, {'t', "ja"}}) {
		t.Errorf("Extensions = %+v", tag.Extensions)
	}

	if value, ok := tag.Extension('T'); !ok || value != "ja" {
		t.Errorf("Extension('T') = %q, %v", value, ok)
	}

	if _, ok := tag.Extension('z'); ok {
		t.Error("Extension('z') found")
	}

	if tag, err := ParseLanguageTag("i-klingon"); err != nil || tag.Grandfathered != "i-klingon" {
		t.Errorf("grandfathered = %+v, %v", tag, err)
	}

	if tag, err := ParseLanguageTag("TR"); err != nil || tag.Locale.Code() != "tr" ||
		tag.Language != "tr" {
		t.Errorf("ParseLanguageTag(TR) = %+v, %v", tag, err)
	}

	if _, err := ParseLanguageTag("en--US"); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("ill-formed tag error = %v", err)
	}
}

func TestCharacter(t *testing.T) {
	character, err := CharacterOf('é')

	if err != nil {
		t.Fatal(err)
	}

	if character.Category != CategoryLl || character.BidiClass != BidiL ||
		character.Decomposition != DecompositionCanonical || character.Uppercase != 'É' ||
		character.Lowercase != 'é' || character.Titlecase != 'É' || character.Decimal != -1 {
		t.Errorf("CharacterOf('é') = %+v", character)
	}

	if namesEnabled() && character.Name != "LATIN SMALL LETTER E WITH ACUTE" {
		t.Errorf("Name = %q", character.Name)
	}

	if paren, _ := CharacterOf('('); !paren.Mirrored || paren.BidiClass != BidiON ||
		paren.Category.Abbreviation() != "Ps" {
		t.Errorf("CharacterOf('(') = %+v", paren)
	}

	if four, _ := CharacterOf('٤'); four.Decimal != 4 || four.Digit != 4 ||
		four.Numeric.Type != NumericDecimal || four.BidiClass != BidiAN {
		t.Errorf("CharacterOf('٤') = %+v", four)
	}

	if _, err := CharacterOf(0x0378); !errors.Is(err, ErrNotFound) {
		t.Errorf("unassigned error = %v", err)
	}

	if _, err := CharacterOf(0x110000); !errors.Is(err, ErrInvalidCodepoint) {
		t.Errorf("invalid error = %v", err)
	}

	if CategoryOf('A') != CategoryLu || CategoryOf(0x0378) != CategoryCn ||
		CategoryLu.String() != "Uppercase_Letter" || !CategoryLu.IsGraphic() ||
		!CategoryMn.IsCombining() || Category(99).Abbreviation() != "" {
		t.Error("categories")
	}

	if BidiAL.Abbreviation() != "AL" || BidiAL.String() != "Arabic_Letter" || !BidiR.IsStrong() ||
		BidiEN.IsStrong() || DecompositionNoBreak.String() != "Nobreak" {
		t.Error("bidi classes and decomposition types")
	}

	for _, test := range []struct {
		r    rune
		want string
		ok   bool
	}{
		{'½', "1/2", true},
		{'Ⅻ', "12", true},
		{'༳', "-1/2", true},
		{'a', "", false},
	} {
		value, ok := NumericValueOf(test.r)

		if ok != test.ok || (ok && value.String() != test.want) {
			t.Errorf("NumericValueOf(%q) = %v, %v", test.r, value, ok)
		}
	}

	if value, _ := NumericValueOf('Ⅻ'); value.Type != NumericNumeric {
		t.Errorf("Ⅻ type = %s", value.Type)
	} else if n, ok := value.Int(); !ok || n != 12 {
		t.Errorf("Ⅻ Int = %d, %v", n, ok)
	}

	if !IsValid(0x10FFFD) || IsValid(0x10FFFF) || IsValid(0xFDD0) || IsValid(0x110000) || IsValid(-1) || !IsGraphic('a') ||
		IsGraphic('\n') || !IsCombining('́') || !IsCJKIdeograph('中') ||
		!IsCJKExtensionIdeograph(0x20000) {
		t.Error("codepoint predicates")
	}

	if EastAsianWidthOf('日') != EastAsianWide || EastAsianWidthOf('a') != EastAsianNarrow ||
		EastAsianWidthOf('±') != EastAsianAmbiguous || EastAsianWide.String() != "W" {
		t.Error("East_Asian_Width")
	}
}

func TestProperties(t *testing.T) {
	properties := Properties()

	if len(properties) < 50 {
		t.Fatalf("Properties() has %d entries", len(properties))
	}

	dash, ok := PropertyByName("dash")

	if !ok || dash.Name() != "Dash" || !dash.IsBinary() {
		t.Fatalf("PropertyByName(dash) = %v, %v", dash, ok)
	}

	if value, err := HasProperty('—', dash); err != nil || !value {
		t.Errorf("HasProperty('—', Dash) = %v, %v", value, err)
	}

	if _, ok := PropertyByName("white space"); !ok {
		t.Error("PropertyByName(white space) not found")
	}

	if _, ok := PropertyByName(""); ok {
		t.Error("PropertyByName(\"\") found")
	}

	script, ok := PropertyByName("Script")

	if !ok || script.IsBinary() {
		t.Fatalf("PropertyByName(Script) = %v, %v", script, ok)
	}

	if value, err := PropertyValue('a', script); err != nil || Script(value).Code() != "Latn" {
		t.Errorf("PropertyValue('a', Script) = %d, %v", value, err)
	}

	if _, err := HasProperty('a', script); err == nil {
		t.Error("HasProperty with an enumerated property succeeded")
	}
}

func TestScriptsBlocksPlanes(t *testing.T) {
	latin, ok := ScriptByCode("latn")

	if !ok || latin.Code() != "Latn" || ScriptOf('a') != latin || !latin.IsPropertyValue() {
		t.Errorf("ScriptByCode(latn) = %v, %v", latin, ok)
	}

	if japanese, ok := ScriptByCode("Jpan"); !ok || japanese.IsPropertyValue() {
		t.Errorf("ScriptByCode(Jpan) = %v, %v", japanese, ok)
	}

	if _, ok := ScriptByCode("Xxxx"); ok {
		t.Error("ScriptByCode(Xxxx) found")
	}

	if ScriptOf('1') != ScriptCommon || ScriptOf('́') != ScriptInherited ||
		ScriptOf(0x0378) != ScriptUnknown || len(Scripts()) < 170 {
		t.Error("special scripts")
	}

	extensions := ScriptExtensions(0x0640)
	arabic, _ := ScriptByCode("Arab")
	syriac, _ := ScriptByCode("Syrc")

	if !slices.Contains(extensions, arabic) || !slices.Contains(extensions, syriac) {
		t.Errorf("ScriptExtensions(U+0640) = %v", extensions)
	}

	if got := ScriptExtensions('a'); !slices.Equal(got, []Script{latin}) {
		t.Errorf("ScriptExtensions('a') = %v", got)
	}

	block, ok := BlockOf('é')

	if !ok || block.Name != "Latin-1 Supplement" || block.First != 0x80 || block.Last != 0xFF ||
		!block.Contains('ÿ') || block.Contains('a') || block.String() != block.Name {
		t.Errorf("BlockOf('é') = %+v, %v", block, ok)
	}

	if _, ok := BlockOf(0x110000); ok {
		t.Error("BlockOf(invalid) found")
	}

	if PlaneOf('a') != 0 || PlaneOf(0x1F600) != 1 || PlaneOf(0x110000).IsValid() ||
		Plane(0).Abbreviation() != "BMP" || Plane(0).Name() != "Basic Multilingual Plane" ||
		Plane(4).Name() != "" || Plane(17).Name() != "" {
		t.Error("planes")
	}
}

func TestEncoding(t *testing.T) {
	utf16, err := Encode("aé😀", UTF16LE)

	if err != nil || !bytes.Equal(utf16, []byte{'a', 0, 0xe9, 0, 0x3d, 0xd8, 0x00, 0xde}) {
		t.Fatalf("Encode(UTF16LE) = %x, %v", utf16, err)
	}

	if text, err := Decode(utf16, UTF16LE, MalformedStop); err != nil || text != "aé😀" {
		t.Errorf("Decode = %q, %v", text, err)
	}

	if utf32, err := Convert(utf16, UTF16LE, UTF32BE, MalformedStop); err != nil ||
		!bytes.Equal(utf32, []byte{0, 0, 0, 'a', 0, 0, 0, 0xe9, 0, 1, 0xf6, 0}) {
		t.Errorf("Convert = %x, %v", utf32, err)
	}

	_, err = Decode([]byte("ab\xc3"), UTF8, MalformedStop)
	var malformed *MalformedInputError

	if !errors.As(err, &malformed) || malformed.Offset != 2 || malformed.Length != 1 ||
		malformed.Reason != TextErrorTruncatedSequence {
		t.Errorf("Decode(truncated) error = %#v", err)
	}

	if text, _ := Decode([]byte("a\xffb"), UTF8, MalformedSkip); text != "ab" {
		t.Errorf("MalformedSkip = %q", text)
	}

	if err := Validate([]byte("abc"), ASCII); err != nil {
		t.Errorf("Validate(ASCII) = %v", err)
	}

	if err := Validate([]byte("é"), ASCII); !errors.Is(err, ErrMalformedInput) {
		t.Errorf("Validate(non-ASCII) = %v", err)
	}

	if count, err := CodepointCount([]byte("aé😀"), UTF8, MalformedStop); err != nil || count != 3 {
		t.Errorf("CodepointCount = %d, %v", count, err)
	}

	for _, test := range []struct {
		data []byte
		want Encoding
	}{
		{[]byte("hello"), UTF8},
		{[]byte{0xff, 0xfe, 'a', 0}, UTF16},
		{[]byte{0xff, 0xfe, 0, 0}, UTF32},
		{[]byte{0xff}, EncodingUnknown},
		{nil, EncodingUnknown},
	} {
		if got := DetectEncoding(test.data); got != test.want {
			t.Errorf("DetectEncoding(%x) = %s, want %s", test.data, got, test.want)
		}
	}

	if empty, err := Encode("", UTF32LE); err != nil || len(empty) != 0 {
		t.Errorf("Encode(\"\") = %x, %v", empty, err)
	}
}

func TestBidi(t *testing.T) {
	paragraph, err := NewParagraph("abc (אבג)", DirectionAuto)

	if err != nil {
		t.Fatal(err)
	}

	if paragraph.Level() != 0 || paragraph.Direction() != LeftToRight || paragraph.Len() != 9 ||
		paragraph.Text() != "abc (אבג)" {
		t.Errorf("paragraph = level %d, %d chars", paragraph.Level(), paragraph.Len())
	}

	if got := paragraph.Levels(); !slices.Equal(got, []uint8{0, 0, 0, 0, 0, 1, 1, 1, 0}) {
		t.Errorf("Levels = %v", got)
	}

	if visual, err := paragraph.Visual(0, paragraph.Len()); err != nil || visual != "abc (גבא)" {
		t.Errorf("Visual = %q, %v", visual, err)
	}

	runs, err := paragraph.Runs(0, paragraph.Len())

	if err != nil || len(runs) != 3 || runs[1].Direction != RightToLeft ||
		runs[1].LogicalStart != 5 || runs[1].LogicalEnd != 8 {
		t.Errorf("Runs = %+v, %v", runs, err)
	}

	chars := paragraph.Chars()

	if chars[5].Rune != 'א' || chars[5].Class != BidiR || chars[5].Offset != 5 {
		t.Errorf("Chars[5] = %+v", chars[5])
	}

	if start, end, err := paragraph.ByteRange(5, 8); err != nil || start != 5 || end != 11 {
		t.Errorf("ByteRange = %d, %d, %v", start, end, err)
	}

	if _, err := paragraph.ReorderLine(3, 99); !errors.Is(err, ErrInvalidArgument) {
		t.Errorf("ReorderLine(out of range) = %v", err)
	}

	rtl, err := NewParagraph("(a)", RightToLeft)

	if err != nil || rtl.Level() != 1 {
		t.Fatalf("RTL paragraph = %v", err)
	}

	if visual, _ := rtl.Visual(0, rtl.Len()); visual != "(a)" {
		t.Errorf("RTL Visual = %q", visual)
	}

	empty, err := NewParagraph("", DirectionAuto)

	if err != nil || empty.Len() != 0 {
		t.Fatalf("empty paragraph = %v", err)
	}

	if visual, err := empty.Visual(0, 0); err != nil || visual != "" {
		t.Errorf("empty Visual = %q, %v", visual, err)
	}

	if runs, err := empty.Runs(0, 0); err != nil || len(runs) != 0 {
		t.Errorf("empty Runs = %v, %v", runs, err)
	}
}

func TestCollation(t *testing.T) {
	order, err := Collate("a", "B")
	requireFeature(t, err)

	if err != nil || order != -1 {
		t.Errorf("Collate(a, B) = %d, %v", order, err)
	}

	primary := Collator{Strength: Primary}

	if order, _ := primary.Compare("a", "Á"); order != 0 {
		t.Errorf("primary Compare(a, Á) = %d", order)
	}

	shifted := Collator{Strength: Quaternary, VariableWeighting: Shifted}

	if order, _ := (Collator{Strength: Tertiary, VariableWeighting: Shifted}).Compare("de-luge",
		"deluge"); order != 0 {
		t.Errorf("shifted tertiary Compare = %d", order)
	}

	if order, _ := shifted.Compare("de-luge", "deluge"); order == 0 {
		t.Error("shifted quaternary Compare = 0")
	}

	a, _ := DefaultCollator.SortKey("a")
	b, _ := DefaultCollator.SortKey("b")

	if len(a) == 0 || bytes.Compare(a, b) >= 0 {
		t.Errorf("SortKey(a) = %x, SortKey(b) = %x", a, b)
	}

	words := []string{"b", "A", "a", "ä", "B"}

	if err := DefaultCollator.Sort(words); err != nil ||
		!slices.Equal(words, []string{"a", "A", "ä", "b", "B"}) {
		t.Errorf("Sort = %q, %v", words, err)
	}
}

func TestIDNA(t *testing.T) {
	ascii, errors, err := IDNAToASCII("Bücher.de")
	requireFeature(t, err)

	if err != nil || errors != 0 || ascii != "xn--bcher-kva.de" {
		t.Errorf("IDNAToASCII = %q, %s, %v", ascii, errors, err)
	}

	if unicode, errors, err := IDNAToUnicode("xn--bcher-kva.de"); err != nil || errors != 0 ||
		unicode != "bücher.de" {
		t.Errorf("IDNAToUnicode = %q, %s, %v", unicode, errors, err)
	}

	if _, errors, err := IDNAToASCII("-abc-.com"); err != nil || errors&IDNAErrorHyphen == 0 ||
		!strings.Contains(errors.String(), "hyphen") {
		t.Errorf("IDNAToASCII(hyphen) errors = %s, %v", errors, err)
	}

	if IDNAErrors(0).String() != "none" ||
		(IDNAErrorHyphen|IDNAErrorBidi).String() != "hyphen|bidi" {
		t.Error("IDNAErrors.String")
	}
}

func TestSecurity(t *testing.T) {
	skeleton, err := ConfusableSkeleton("paypal")
	requireFeature(t, err)

	if other, _ := ConfusableSkeleton("pаypal"); err != nil || skeleton != other {
		t.Errorf("skeletons %q and %q differ, %v", skeleton, other, err)
	}

	if confusable, err := IsConfusable("paypal", "pаypal"); err != nil || !confusable {
		t.Errorf("IsConfusable = %v, %v", confusable, err)
	}

	if confusable, _ := IsConfusable("paypal", "google"); confusable {
		t.Error("IsConfusable(paypal, google)")
	}

	latin, _ := ScriptByCode("Latn")

	for _, test := range []struct {
		input   string
		kind    ScriptSetKind
		scripts []Script
	}{
		{"Circle", ScriptSetResolved, []Script{latin}},
		{"Сirclе", ScriptSetEmpty, nil},
		{"123", ScriptSetAll, nil},
	} {
		scripts, kind, err := ResolvedScripts(test.input)

		if err != nil || kind != test.kind || !slices.Equal(scripts, test.scripts) {
			t.Errorf("ResolvedScripts(%q) = %v, %d, %v", test.input, scripts, kind, err)
		}
	}

	// Japanese resolves to several scripts at once.
	if scripts, kind, _ := ResolvedScripts("ひらがな漢字"); kind != ScriptSetResolved ||
		len(scripts) == 0 {
		t.Errorf("ResolvedScripts(Japanese) = %v, %d", scripts, kind)
	}
}

func TestEmoji(t *testing.T) {
	if properties := EmojiPropertiesOf('😀'); !properties.Emoji || !properties.Presentation ||
		!properties.ExtendedPictographic || properties.Modifier {
		t.Errorf("EmojiPropertiesOf(😀) = %+v", properties)
	}

	if !IsEmoji('😀') || !IsEmoji('1') || IsEmojiPresentation('1') ||
		!IsEmojiModifier(0x1F3FB) || !IsEmojiModifierBase('👍') || !IsEmojiComponent('#') ||
		!IsExtendedPictographic('😀') || IsEmoji('a') {
		t.Error("emoji predicates")
	}

	for _, test := range []struct {
		input string
		kind  EmojiSequenceType
	}{
		{"🇮🇹", EmojiSequenceFlag},
		{"1️⃣", EmojiSequenceKeycap},
		{"👍🏽", EmojiSequenceModifier},
		{"👨‍👩‍👧", EmojiSequenceZWJ},
	} {
		sequence, ok := EmojiSequenceOf(test.input)

		if !ok || sequence.Type != test.kind {
			t.Errorf("EmojiSequenceOf(%q) = %+v, %v", test.input, sequence, ok)
		}

		if !IsEmojiSequence(test.input) || !IsRGIEmoji(test.input) {
			t.Errorf("%q is not an RGI emoji sequence", test.input)
		}
	}

	if _, ok := EmojiSequenceOf("ab"); ok || IsEmojiSequence("ab") || IsRGIEmoji("") {
		t.Error("non-emoji sequences")
	}
}

func TestHangul(t *testing.T) {
	if syllable, ok := HangulCompose(0x1112, 0x1161, 0x11AB); !ok || syllable != '한' {
		t.Errorf("HangulCompose = %U, %v", syllable, ok)
	}

	if syllable, ok := HangulCompose(0x1100, 0x1161, 0); !ok || syllable != '가' {
		t.Errorf("HangulCompose(no trailing) = %U, %v", syllable, ok)
	}

	if _, ok := HangulCompose('a', 0x1161, 0); ok {
		t.Error("HangulCompose(a) succeeded")
	}

	if l, v, tr, ok := HangulDecompose('가'); !ok || l != 0x1100 || v != 0x1161 || tr != 0 {
		t.Errorf("HangulDecompose(가) = %U %U %U %v", l, v, tr, ok)
	}

	if _, _, _, ok := HangulDecompose('a'); ok {
		t.Error("HangulDecompose(a) succeeded")
	}

	if HangulSyllableName('가') != "HANGUL SYLLABLE GA" || HangulSyllableName('a') != "" {
		t.Error("HangulSyllableName")
	}

	if !IsHangulSyllable('가') || !IsHangulJamo(0x1100) || !IsHangulLeadingJamo(0x1100) ||
		!IsHangulVowelJamo(0x1161) || !IsHangulTrailingJamo(0x11AB) || IsHangulJamo('가') {
		t.Error("Hangul predicates")
	}
}

func TestFeatureDisabled(t *testing.T) {
	// Every optional feature either works or reports ErrFeatureNotEnabled.
	if _, err := Collate("a", "b"); err != nil && !errors.Is(err, ErrFeatureNotEnabled) {
		t.Errorf("Collate error = %v", err)
	}

	if _, _, err := IDNAToASCII("a.b"); err != nil && !errors.Is(err, ErrFeatureNotEnabled) {
		t.Errorf("IDNAToASCII error = %v", err)
	}

	if _, err := IsConfusable("a", "b"); err != nil && !errors.Is(err, ErrFeatureNotEnabled) {
		t.Errorf("IsConfusable error = %v", err)
	}

	// Hangul syllable names are derived, so HangulSyllableName works without the name data.
	if HangulSyllableName('가') != "HANGUL SYLLABLE GA" {
		t.Error("HangulSyllableName without names")
	}

	// Without the name data, the library's placeholder is passed through, as in C++ and Rust.
	if !namesEnabled() {
		for r, want := range map[rune]string{
			'é':     "Codepoint U+00E9",
			'가':     "Codepoint U+AC00",
			0x1F600: "Codepoint U+1F600",
		} {
			if got := Name(r); got != want {
				t.Errorf("Name(%U) = %q, want %q", r, got, want)
			}
		}
	} else if Name('가') != "HANGUL SYLLABLE GA" {
		t.Errorf("Name(가) = %q", Name('가'))
	}

	if Name(0x0378) != "" || Name(-1) != "" {
		t.Error("Name of an unassigned or invalid codepoint is not empty")
	}
}
