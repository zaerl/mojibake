// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

import (
	"strconv"
	"strings"
)

// Category is a General_Category value.
type Category int

// The General_Category values. categoryNames is indexed by them.
const (
	CategoryCn Category = C.MJB_CATEGORY_CN // Unassigned
	CategoryLu Category = C.MJB_CATEGORY_LU // Uppercase_Letter
	CategoryLl Category = C.MJB_CATEGORY_LL // Lowercase_Letter
	CategoryLt Category = C.MJB_CATEGORY_LT // Titlecase_Letter
	CategoryLm Category = C.MJB_CATEGORY_LM // Modifier_Letter
	CategoryLo Category = C.MJB_CATEGORY_LO // Other_Letter
	CategoryMn Category = C.MJB_CATEGORY_MN // Nonspacing_Mark
	CategoryMc Category = C.MJB_CATEGORY_MC // Spacing_Mark
	CategoryMe Category = C.MJB_CATEGORY_ME // Enclosing_Mark
	CategoryNd Category = C.MJB_CATEGORY_ND // Decimal_Number
	CategoryNl Category = C.MJB_CATEGORY_NL // Letter_Number
	CategoryNo Category = C.MJB_CATEGORY_NO // Other_Number
	CategoryPc Category = C.MJB_CATEGORY_PC // Connector_Punctuation
	CategoryPd Category = C.MJB_CATEGORY_PD // Dash_Punctuation
	CategoryPs Category = C.MJB_CATEGORY_PS // Open_Punctuation
	CategoryPe Category = C.MJB_CATEGORY_PE // Close_Punctuation
	CategoryPi Category = C.MJB_CATEGORY_PI // Initial_Punctuation
	CategoryPf Category = C.MJB_CATEGORY_PF // Final_Punctuation
	CategoryPo Category = C.MJB_CATEGORY_PO // Other_Punctuation
	CategorySm Category = C.MJB_CATEGORY_SM // Math_Symbol
	CategorySc Category = C.MJB_CATEGORY_SC // Currency_Symbol
	CategorySk Category = C.MJB_CATEGORY_SK // Modifier_Symbol
	CategorySo Category = C.MJB_CATEGORY_SO // Other_Symbol
	CategoryZs Category = C.MJB_CATEGORY_ZS // Space_Separator
	CategoryZl Category = C.MJB_CATEGORY_ZL // Line_Separator
	CategoryZp Category = C.MJB_CATEGORY_ZP // Paragraph_Separator
	CategoryCc Category = C.MJB_CATEGORY_CC // Control
	CategoryCf Category = C.MJB_CATEGORY_CF // Format
	CategoryCs Category = C.MJB_CATEGORY_CS // Surrogate
	CategoryCo Category = C.MJB_CATEGORY_CO // Private_Use
)

var categoryNames = [...][2]string{
	{"Cn", "Unassigned"}, {"Lu", "Uppercase_Letter"}, {"Ll", "Lowercase_Letter"},
	{"Lt", "Titlecase_Letter"}, {"Lm", "Modifier_Letter"}, {"Lo", "Other_Letter"},
	{"Mn", "Nonspacing_Mark"}, {"Mc", "Spacing_Mark"}, {"Me", "Enclosing_Mark"},
	{"Nd", "Decimal_Number"}, {"Nl", "Letter_Number"}, {"No", "Other_Number"},
	{"Pc", "Connector_Punctuation"}, {"Pd", "Dash_Punctuation"}, {"Ps", "Open_Punctuation"},
	{"Pe", "Close_Punctuation"}, {"Pi", "Initial_Punctuation"}, {"Pf", "Final_Punctuation"},
	{"Po", "Other_Punctuation"}, {"Sm", "Math_Symbol"}, {"Sc", "Currency_Symbol"},
	{"Sk", "Modifier_Symbol"}, {"So", "Other_Symbol"}, {"Zs", "Space_Separator"},
	{"Zl", "Line_Separator"}, {"Zp", "Paragraph_Separator"}, {"Cc", "Control"},
	{"Cf", "Format"}, {"Cs", "Surrogate"}, {"Co", "Private_Use"},
}

// Abbreviation returns the short name of the category, such as "Lu".
func (c Category) Abbreviation() string {
	if c < 0 || int(c) >= len(categoryNames) {
		return ""
	}

	return categoryNames[c][0]
}

// String returns the long name of the category, such as "Uppercase_Letter".
func (c Category) String() string {
	if c < 0 || int(c) >= len(categoryNames) {
		return "Category(" + strconv.Itoa(int(c)) + ")"
	}

	return categoryNames[c][1]
}

// IsGraphic reports whether the category is graphic: a letter, mark, number, punctuation,
// symbol, or space separator.
func (c Category) IsGraphic() bool {
	return bool(C.mjb_category_is_graphic(C.mjb_category(c)))
}

// IsCombining reports whether the category is a mark (Mn, Mc, or Me).
func (c Category) IsCombining() bool {
	return bool(C.mjb_category_is_combining(C.mjb_category(c)))
}

// BidiClass is a Bidi_Class value.
type BidiClass int

// The Bidi_Class values. bidiNames is indexed by them.
const (
	BidiL   BidiClass = C.MJB_PR_BIDI_CLASS_L   // Left_To_Right
	BidiR   BidiClass = C.MJB_PR_BIDI_CLASS_R   // Right_To_Left
	BidiAL  BidiClass = C.MJB_PR_BIDI_CLASS_AL  // Arabic_Letter
	BidiEN  BidiClass = C.MJB_PR_BIDI_CLASS_EN  // European_Number
	BidiES  BidiClass = C.MJB_PR_BIDI_CLASS_ES  // European_Separator
	BidiET  BidiClass = C.MJB_PR_BIDI_CLASS_ET  // European_Terminator
	BidiAN  BidiClass = C.MJB_PR_BIDI_CLASS_AN  // Arabic_Number
	BidiCS  BidiClass = C.MJB_PR_BIDI_CLASS_CS  // Common_Separator
	BidiNSM BidiClass = C.MJB_PR_BIDI_CLASS_NSM // Nonspacing_Mark
	BidiBN  BidiClass = C.MJB_PR_BIDI_CLASS_BN  // Boundary_Neutral
	BidiB   BidiClass = C.MJB_PR_BIDI_CLASS_B   // Paragraph_Separator
	BidiS   BidiClass = C.MJB_PR_BIDI_CLASS_S   // Segment_Separator
	BidiWS  BidiClass = C.MJB_PR_BIDI_CLASS_WS  // White_Space
	BidiON  BidiClass = C.MJB_PR_BIDI_CLASS_ON  // Other_Neutral
	BidiLRE BidiClass = C.MJB_PR_BIDI_CLASS_LRE // Left_To_Right_Embedding
	BidiLRO BidiClass = C.MJB_PR_BIDI_CLASS_LRO // Left_To_Right_Override
	BidiRLE BidiClass = C.MJB_PR_BIDI_CLASS_RLE // Right_To_Left_Embedding
	BidiRLO BidiClass = C.MJB_PR_BIDI_CLASS_RLO // Right_To_Left_Override
	BidiPDF BidiClass = C.MJB_PR_BIDI_CLASS_PDF // Pop_Directional_Format
	BidiLRI BidiClass = C.MJB_PR_BIDI_CLASS_LRI // Left_To_Right_Isolate
	BidiRLI BidiClass = C.MJB_PR_BIDI_CLASS_RLI // Right_To_Left_Isolate
	BidiFSI BidiClass = C.MJB_PR_BIDI_CLASS_FSI // First_Strong_Isolate
	BidiPDI BidiClass = C.MJB_PR_BIDI_CLASS_PDI // Pop_Directional_Isolate
)

var bidiNames = [...][2]string{
	{"", ""}, {"L", "Left_To_Right"}, {"R", "Right_To_Left"}, {"AL", "Arabic_Letter"},
	{"EN", "European_Number"}, {"ES", "European_Separator"}, {"ET", "European_Terminator"},
	{"AN", "Arabic_Number"}, {"CS", "Common_Separator"}, {"NSM", "Nonspacing_Mark"},
	{"BN", "Boundary_Neutral"}, {"B", "Paragraph_Separator"}, {"S", "Segment_Separator"},
	{"WS", "White_Space"}, {"ON", "Other_Neutral"}, {"LRE", "Left_To_Right_Embedding"},
	{"LRO", "Left_To_Right_Override"}, {"RLE", "Right_To_Left_Embedding"},
	{"RLO", "Right_To_Left_Override"}, {"PDF", "Pop_Directional_Format"},
	{"LRI", "Left_To_Right_Isolate"}, {"RLI", "Right_To_Left_Isolate"},
	{"FSI", "First_Strong_Isolate"}, {"PDI", "Pop_Directional_Isolate"},
}

// Abbreviation returns the short name of the class, such as "AL".
func (b BidiClass) Abbreviation() string {
	if b <= 0 || int(b) >= len(bidiNames) {
		return ""
	}

	return bidiNames[b][0]
}

// String returns the long name of the class, such as "Arabic_Letter".
func (b BidiClass) String() string {
	if b <= 0 || int(b) >= len(bidiNames) {
		return "BidiClass(" + strconv.Itoa(int(b)) + ")"
	}

	return bidiNames[b][1]
}

// IsStrong reports whether the class is a strong direction: L, R, or AL.
func (b BidiClass) IsStrong() bool {
	return b == BidiL || b == BidiR || b == BidiAL
}

// DecompositionType is a Decomposition_Type value.
type DecompositionType int

// The decomposition types. decompositionNames is indexed by them.
const (
	DecompositionNone      DecompositionType = C.MJB_DECOMPOSITION_NONE
	DecompositionCanonical DecompositionType = C.MJB_DECOMPOSITION_CANONICAL
	DecompositionCircle    DecompositionType = C.MJB_DECOMPOSITION_CIRCLE
	DecompositionCompat    DecompositionType = C.MJB_DECOMPOSITION_COMPAT
	DecompositionFinal     DecompositionType = C.MJB_DECOMPOSITION_FINAL
	DecompositionFont      DecompositionType = C.MJB_DECOMPOSITION_FONT
	DecompositionFraction  DecompositionType = C.MJB_DECOMPOSITION_FRACTION
	DecompositionInitial   DecompositionType = C.MJB_DECOMPOSITION_INITIAL
	DecompositionIsolated  DecompositionType = C.MJB_DECOMPOSITION_ISOLATED
	DecompositionMedial    DecompositionType = C.MJB_DECOMPOSITION_MEDIAL
	DecompositionNarrow    DecompositionType = C.MJB_DECOMPOSITION_NARROW
	DecompositionNoBreak   DecompositionType = C.MJB_DECOMPOSITION_NOBREAK
	DecompositionSmall     DecompositionType = C.MJB_DECOMPOSITION_SMALL
	DecompositionSquare    DecompositionType = C.MJB_DECOMPOSITION_SQUARE
	DecompositionSub       DecompositionType = C.MJB_DECOMPOSITION_SUB
	DecompositionSuper     DecompositionType = C.MJB_DECOMPOSITION_SUPER
	DecompositionVertical  DecompositionType = C.MJB_DECOMPOSITION_VERTICAL
	DecompositionWide      DecompositionType = C.MJB_DECOMPOSITION_WIDE
)

var decompositionNames = [...]string{
	"None", "Canonical", "Circle", "Compat", "Final", "Font", "Fraction", "Initial", "Isolated",
	"Medial", "Narrow", "Nobreak", "Small", "Square", "Sub", "Super", "Vertical", "Wide",
}

// String returns the long name of the type, such as "Canonical" or "Nobreak".
func (d DecompositionType) String() string {
	if d < 0 || int(d) >= len(decompositionNames) {
		return "DecompositionType(" + strconv.Itoa(int(d)) + ")"
	}

	return decompositionNames[d]
}

// NumericType is a Numeric_Type value.
type NumericType int

// The numeric types.
const (
	NumericNone NumericType = iota
	// NumericDecimal is a decimal digit of a positional system, such as "٤".
	NumericDecimal
	// NumericDigit is a digit that is not positional, such as "²".
	NumericDigit
	// NumericNumeric is any other number, such as "½" or "Ⅻ".
	NumericNumeric
)

// String returns "None", "Decimal", "Digit", or "Numeric".
func (n NumericType) String() string {
	switch n {
	case NumericDecimal:
		return "Decimal"
	case NumericDigit:
		return "Digit"
	case NumericNumeric:
		return "Numeric"
	}

	return "None"
}

// NumericValue is an exact Numeric_Value: Numerator / Denominator.
type NumericValue struct {
	Type        NumericType
	Numerator   int64
	Denominator int64
}

// Float64 returns the value as a floating-point number. Fractions such as 1/3 are rounded.
func (n NumericValue) Float64() float64 {
	return float64(n.Numerator) / float64(n.Denominator)
}

// Int returns the value and true if it is an integer, as for "Ⅻ" (12).
func (n NumericValue) Int() (int64, bool) {
	return n.Numerator, n.Denominator == 1
}

// String writes the value as in UnicodeData.txt: "12", "1/2", or "-1/2".
func (n NumericValue) String() string {
	if n.Denominator == 0 {
		return ""
	}

	if n.Denominator == 1 {
		return strconv.FormatInt(n.Numerator, 10)
	}

	return strconv.FormatInt(n.Numerator, 10) + "/" + strconv.FormatInt(n.Denominator, 10)
}

// parseNumeric parses a UnicodeData.txt numeric field such as "5", "-1/2", or "1/160", with the
// decimal and digit fields that give its type.
func parseNumeric(field string, decimal, digit C.int) (NumericValue, bool) {
	if field == "" {
		return NumericValue{}, false
	}

	numerator, denominator, fraction := strings.Cut(field, "/")
	value := NumericValue{Type: NumericNumeric, Denominator: 1}
	var err error

	if value.Numerator, err = strconv.ParseInt(numerator, 10, 64); err != nil {
		return NumericValue{}, false
	}

	if fraction {
		if value.Denominator, err = strconv.ParseInt(denominator, 10, 64); err != nil ||
			value.Denominator <= 0 {
			return NumericValue{}, false
		}
	}

	if decimal >= 0 && decimal <= 9 {
		value.Type = NumericDecimal
	} else if digit >= 0 && digit <= 9 {
		value.Type = NumericDigit
	}

	return value, true
}

// Character is the UnicodeData.txt record of a codepoint.
type Character struct {
	Codepoint rune
	// Name is the character name, such as "LATIN SMALL LETTER E WITH ACUTE", or "" when the
	// character has none or the library is built with the mojibake_no_names tag. Use
	// [HangulSyllableName] for a Hangul syllable name that works without the name data.
	Name string
	// Category is the General_Category.
	Category Category
	// CombiningClass is the Canonical_Combining_Class: 0 for starters, 230 for most marks above.
	CombiningClass uint8
	// BidiClass is the Bidi_Class.
	BidiClass BidiClass
	// Decomposition is the Decomposition_Type, or DecompositionNone.
	Decomposition DecompositionType
	// Decimal is the value of a decimal digit, or -1.
	Decimal int
	// Digit is the value of a digit, or -1.
	Digit int
	// Numeric is the Numeric_Value, valid when Numeric.Type is not NumericNone.
	Numeric NumericValue
	// Mirrored is the Bidi_Mirrored property, as for "(".
	Mirrored bool
	// Uppercase, Lowercase, and Titlecase are the simple case mappings: the character itself
	// when it has none.
	Uppercase rune
	Lowercase rune
	Titlecase rune
}

// CharacterOf returns the UnicodeData.txt record of r. It returns [ErrNotFound] for an
// unassigned codepoint and [ErrInvalidCodepoint] for a value that is not a codepoint.
func CharacterOf(r rune) (Character, error) {
	var raw C.mjb_character

	if r < 0 || r > 0x10FFFF {
		return Character{}, ErrInvalidCodepoint
	}

	if err := check(C.mjb_codepoint_info(C.mjb_codepoint(r), &raw), nil); err != nil {
		return Character{}, err
	}

	mapping := func(value C.mjb_codepoint, fallback rune) rune {
		if value == 0 {
			return fallback
		}

		return rune(value)
	}

	character := Character{
		Codepoint:      r,
		Name:           characterName(field(raw.name[:])),
		Category:       Category(raw.category),
		CombiningClass: uint8(raw.combining),
		BidiClass:      BidiClass(raw.bidirectional),
		Decomposition:  DecompositionType(raw.decomposition),
		Decimal:        int(raw.decimal),
		Digit:          int(raw.digit),
		Mirrored:       bool(raw.mirrored),
		Uppercase:      mapping(raw.uppercase, r),
		Lowercase:      mapping(raw.lowercase, r),
	}

	character.Titlecase = mapping(raw.titlecase, character.Uppercase)

	if character.Decimal < 0 || character.Decimal > 9 {
		character.Decimal = -1
	}

	if character.Digit < 0 || character.Digit > 9 {
		character.Digit = -1
	}

	character.Numeric, _ = parseNumeric(field(raw.numeric[:]), raw.decimal, raw.digit)

	return character, nil
}

// characterName drops the "Codepoint U+XXXX" placeholder that the library writes for some
// characters when it is built without the name data.
func characterName(name string) string {
	if strings.HasPrefix(name, "Codepoint U+") {
		return ""
	}

	return name
}

// CategoryOf returns the General_Category of r, [CategoryCn] when it is unassigned.
func CategoryOf(r rune) Category {
	character, err := CharacterOf(r)

	if err != nil {
		return CategoryCn
	}

	return character.Category
}

// Name returns the character name of r, or "" when it has none.
func Name(r rune) string {
	character, _ := CharacterOf(r)

	return character.Name
}

// NumericValueOf returns the Numeric_Value of r and whether it has one: "½" is 1/2.
func NumericValueOf(r rune) (NumericValue, bool) {
	var raw C.mjb_numeric_value

	if r < 0 || r > 0x10FFFF {
		return NumericValue{}, false
	}

	if C.mjb_codepoint_numeric_value(C.mjb_codepoint(r), &raw) != C.MJB_STATUS_OK {
		return NumericValue{}, false
	}

	return parseNumeric(field(raw.numeric[:]), raw.decimal, raw.digit)
}

func codepoint(r rune) C.mjb_codepoint {
	if r < 0 {
		return C.MJB_CODEPOINT_NOT_VALID
	}

	return C.mjb_codepoint(r)
}

// IsValid reports whether r is a Unicode codepoint, U+0000 to U+10FFFF, that is not a
// noncharacter such as U+FFFE or U+FDD0.
func IsValid(r rune) bool { return bool(C.mjb_codepoint_is_valid(codepoint(r))) }

// IsGraphic reports whether r is a graphic character.
func IsGraphic(r rune) bool { return bool(C.mjb_codepoint_is_graphic(codepoint(r))) }

// IsCombining reports whether r is a combining mark.
func IsCombining(r rune) bool { return bool(C.mjb_codepoint_is_combining(codepoint(r))) }

// IsCJKIdeograph reports whether r is a CJK unified ideograph.
func IsCJKIdeograph(r rune) bool { return bool(C.mjb_codepoint_is_cjk_ideograph(codepoint(r))) }

// IsCJKExtensionIdeograph reports whether r is in a CJK unified ideograph extension block.
func IsCJKExtensionIdeograph(r rune) bool {
	return bool(C.mjb_codepoint_is_cjk_extension_ideograph(codepoint(r)))
}

// IsIDStart reports whether r has the ID_Start property (UAX #31).
func IsIDStart(r rune) bool { return bool(C.mjb_codepoint_is_id_start(codepoint(r))) }

// IsIDContinue reports whether r has the ID_Continue property (UAX #31).
func IsIDContinue(r rune) bool { return bool(C.mjb_codepoint_is_id_continue(codepoint(r))) }

// IsXIDStart reports whether r has the XID_Start property (UAX #31).
func IsXIDStart(r rune) bool { return bool(C.mjb_codepoint_is_xid_start(codepoint(r))) }

// IsXIDContinue reports whether r has the XID_Continue property (UAX #31).
func IsXIDContinue(r rune) bool { return bool(C.mjb_codepoint_is_xid_continue(codepoint(r))) }

// IsPatternSyntax reports whether r has the Pattern_Syntax property (UAX #31).
func IsPatternSyntax(r rune) bool { return bool(C.mjb_codepoint_is_pattern_syntax(codepoint(r))) }

// IsPatternWhiteSpace reports whether r has the Pattern_White_Space property (UAX #31).
func IsPatternWhiteSpace(r rune) bool {
	return bool(C.mjb_codepoint_is_pattern_white_space(codepoint(r)))
}

// EastAsianWidth is an East_Asian_Width value (UAX #11).
type EastAsianWidth int

// The East_Asian_Width values.
const (
	EastAsianAmbiguous EastAsianWidth = C.MJB_EAW_AMBIGUOUS
	EastAsianFullWidth EastAsianWidth = C.MJB_EAW_FULL_WIDTH
	EastAsianHalfWidth EastAsianWidth = C.MJB_EAW_HALF_WIDTH
	EastAsianNeutral   EastAsianWidth = C.MJB_EAW_NEUTRAL
	EastAsianNarrow    EastAsianWidth = C.MJB_EAW_NARROW
	EastAsianWide      EastAsianWidth = C.MJB_EAW_WIDE
)

// String returns the short name of the width, such as "W".
func (e EastAsianWidth) String() string {
	switch e {
	case EastAsianAmbiguous:
		return "A"
	case EastAsianFullWidth:
		return "F"
	case EastAsianHalfWidth:
		return "H"
	case EastAsianNeutral:
		return "N"
	case EastAsianNarrow:
		return "Na"
	case EastAsianWide:
		return "W"
	}

	return "EastAsianWidth(" + strconv.Itoa(int(e)) + ")"
}

// EastAsianWidthOf returns the East_Asian_Width of r. Unassigned codepoints are
// [EastAsianNeutral], except in the ranges that default to [EastAsianWide].
func EastAsianWidthOf(r rune) EastAsianWidth {
	var width C.mjb_east_asian_width

	if C.mjb_codepoint_east_asian_width(codepoint(r), &width) != C.MJB_STATUS_OK {
		return EastAsianNeutral
	}

	return EastAsianWidth(width)
}

// Property is a Unicode character property, for [HasProperty] and [PropertyValue].
type Property int

// unknownProperty is the name mjb_property_name returns for an out-of-range property.
const unknownProperty = "Unknown"

// Properties returns every property the library knows, in the order of the C mjb_property enum.
func Properties() []Property {
	var properties []Property

	for property := Property(0); property.rawName() != unknownProperty; property++ {
		properties = append(properties, property)
	}

	return properties
}

// PropertyByName looks up a property by its long name, such as "White_Space" or
// "kTotalStrokes". Matching ignores ASCII case, spaces, hyphens, and underscores (UAX #44 LM3).
// Short aliases such as "WSpace" are not recognized.
func PropertyByName(name string) (Property, bool) {
	wanted := loose(name)

	if wanted == "" {
		return 0, false
	}

	for _, property := range Properties() {
		if loose(property.Name()) == wanted {
			return property, true
		}
	}

	return 0, false
}

func (p Property) rawName() string {
	name := C.mjb_property_name(C.mjb_property(p))

	if name == nil {
		return unknownProperty
	}

	return C.GoString(name)
}

// Name returns the long name of the property, such as "Alphabetic".
func (p Property) Name() string {
	return p.rawName()
}

// String returns the long name of the property.
func (p Property) String() string {
	return p.rawName()
}

// IsBinary reports whether the property is binary, read with [HasProperty]. Other properties are
// read with [PropertyValue].
func (p Property) IsBinary() bool {
	var value C.bool

	return C.mjb_codepoint_property_binary(0, C.mjb_property(p), &value) == C.MJB_STATUS_OK
}

// HasProperty returns the value of a binary property of r: HasProperty('—', dash) is true.
func HasProperty(r rune, p Property) (bool, error) {
	var value C.bool

	if err := check(C.mjb_codepoint_property_binary(codepoint(r), C.mjb_property(p), &value),
		nil); err != nil {
		return false, err
	}

	return bool(value), nil
}

// PropertyValue returns the stored value of a non-binary property of r: the integer of its C
// enum, such as a [Script] for "Script", or a codepoint for a mapping such as
// "Bidi_Mirroring_Glyph".
func PropertyValue(r rune, p Property) (int, error) {
	var value C.int32_t

	if err := check(C.mjb_codepoint_property_int(codepoint(r), C.mjb_property(p), &value),
		nil); err != nil {
		return 0, err
	}

	return int(value), nil
}

// loose implements UAX #44 LM3: ignore case, whitespace, hyphens, and underscores.
func loose(name string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '-', '_':
			return -1
		}

		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}

		return r
	}, name)
}

// Script is a Unicode script, identified by its ISO 15924 code.
type Script int

// Some scripts with special meaning.
const (
	// ScriptNone is the zero value, no script.
	ScriptNone Script = C.MJB_SC_NOT_SET
	// ScriptCommon is Zyyy, the script of characters shared by several scripts, such as digits.
	ScriptCommon Script = C.MJB_SC_ZYYY
	// ScriptInherited is Zinh, the script of marks that take the script of their base.
	ScriptInherited Script = C.MJB_SC_ZINH
	// ScriptUnknown is Zzzz, the script of unassigned, private-use, and surrogate codepoints.
	ScriptUnknown Script = C.MJB_SC_ZZZZ
)

// Scripts returns every script, in the order of the C mjb_script enum: the Script property
// values, then the UTS #39 writing-system values Hanb, Jpan, and Kore.
func Scripts() []Script {
	scripts := make([]Script, 0, C.MJB_SC_COUNT-1)

	for script := Script(1); script < C.MJB_SC_COUNT; script++ {
		scripts = append(scripts, script)
	}

	return scripts
}

// ScriptByCode returns the script whose ISO 15924 code is code, ignoring ASCII case.
func ScriptByCode(code string) (Script, bool) {
	for _, script := range Scripts() {
		if strings.EqualFold(script.Code(), code) {
			return script, true
		}
	}

	return ScriptNone, false
}

// Code returns the four-letter ISO 15924 code of the script, such as "Latn".
func (s Script) Code() string {
	code := C.mjb_script_code(C.mjb_script(s))

	if code == nil {
		return ""
	}

	return C.GoString(code)
}

// String returns the ISO 15924 code of the script.
func (s Script) String() string {
	return s.Code()
}

// IsPropertyValue reports whether the script is a value of the Script property, false for the
// UTS #39 writing-system values Hanb, Jpan, and Kore.
func (s Script) IsPropertyValue() bool {
	return s > ScriptNone && s < C.MJB_SC_PROPERTY_COUNT
}

// ScriptOf returns the Script property of r.
func ScriptOf(r rune) Script {
	return Script(C.mjb_codepoint_script(codepoint(r)))
}

// ScriptExtensions returns the Script_Extensions property of r: the scripts it is used with,
// such as Arabic and Syriac for U+0640 ARABIC TATWEEL.
func ScriptExtensions(r rune) []Script {
	return readScripts(func(scripts *C.mjb_script, count *C.size_t) C.mjb_status {
		return C.mjb_codepoint_script_extensions(codepoint(r), scripts, count)
	})
}

// readScripts calls a function that writes up to *count scripts and stores the number it needs.
func readScripts(call func(*C.mjb_script, *C.size_t) C.mjb_status) []Script {
	buffer := make([]C.mjb_script, 8)

	for {
		count := C.size_t(len(buffer))
		status := call(&buffer[0], &count)

		if status == C.MJB_STATUS_OUTPUT_TOO_SMALL || int(count) > len(buffer) {
			buffer = make([]C.mjb_script, count)
			continue
		}

		if status != C.MJB_STATUS_OK {
			return nil
		}

		scripts := make([]Script, count)

		for i := range scripts {
			scripts[i] = Script(buffer[i])
		}

		return scripts
	}
}

// Block is a Unicode block, such as "Basic Latin" (U+0000 to U+007F).
type Block struct {
	// ID is the value of the C mjb_block enum.
	ID int
	// Name is the block name, such as "Latin-1 Supplement".
	Name string
	// First and Last are the first and last codepoints of the block, unassigned ones included.
	First rune
	Last  rune
}

// BlockOf returns the block that contains r, and whether there is one.
func BlockOf(r rune) (Block, bool) {
	var raw C.mjb_block_info

	if C.mjb_codepoint_block(codepoint(r), &raw) != C.MJB_STATUS_OK {
		return Block{}, false
	}

	return Block{ID: int(raw.id), Name: field(raw.name[:]), First: rune(raw.start),
		Last: rune(raw.end)}, true
}

// Contains reports whether r is in the block.
func (b Block) Contains(r rune) bool {
	return r >= b.First && r <= b.Last
}

// String returns the block name.
func (b Block) String() string {
	return b.Name
}

// Plane is a Unicode plane, 0 to 16.
type Plane int

// PlaneOf returns the plane of r, or -1 if r is not a codepoint.
func PlaneOf(r rune) Plane {
	return Plane(C.mjb_codepoint_plane(codepoint(r)))
}

// IsValid reports whether the plane is 0 to 16.
func (p Plane) IsValid() bool {
	return bool(C.mjb_plane_is_valid(C.mjb_plane(p)))
}

// Name returns the name of the plane, such as "Basic Multilingual Plane", or "" for the
// unassigned planes 4 to 13.
func (p Plane) Name() string {
	return planeName(p, false)
}

// Abbreviation returns the abbreviation of the plane, such as "BMP", or "" for an unassigned
// plane.
func (p Plane) Abbreviation() string {
	return planeName(p, true)
}

// String returns the name of the plane.
func (p Plane) String() string {
	return p.Name()
}

func planeName(p Plane, abbreviation bool) string {
	if !p.IsValid() {
		return ""
	}

	name := C.mjb_plane_name(C.mjb_plane(p), C.bool(abbreviation))

	if name == nil {
		return ""
	}

	if value := C.GoString(name); value != "Unassigned" {
		return value
	}

	return ""
}

// Fail the build when a C enum gains or loses values that the name tables above do not cover:
// indexing a one-element array with a non-zero constant is a compile-time error.
var (
	_ = [1]struct{}{}[len(categoryNames)-(C.MJB_CATEGORY_CO+1)]
	_ = [1]struct{}{}[len(bidiNames)-C.MJB_BIDI_CLASS_COUNT]
	_ = [1]struct{}{}[len(decompositionNames)-(C.MJB_DECOMPOSITION_WIDE+1)]
	_ = [1]struct{}{}[(C.MJB_EAW_COUNT-1)-C.MJB_EAW_WIDE]
)
