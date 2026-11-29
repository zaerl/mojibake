// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

// Form is a Unicode normalization form (UAX #15).
type Form int

// The normalization forms.
const (
	// NFC is canonical decomposition followed by canonical composition.
	NFC Form = C.MJB_NORMALIZATION_NFC
	// NFD is canonical decomposition.
	NFD Form = C.MJB_NORMALIZATION_NFD
	// NFKC is compatibility decomposition followed by canonical composition.
	NFKC Form = C.MJB_NORMALIZATION_NFKC
	// NFKD is compatibility decomposition.
	NFKD Form = C.MJB_NORMALIZATION_NFKD
)

// String returns the name of the form, such as "NFC".
func (f Form) String() string {
	switch f {
	case NFC:
		return "NFC"
	case NFD:
		return "NFD"
	case NFKC:
		return "NFKC"
	case NFKD:
		return "NFKD"
	}

	return "Form(?)"
}

// Normalize returns s in the normalization form f. It returns s itself when s is already
// normalized.
func Normalize(s string, f Form) (string, error) {
	var result C.mjb_result

	status := C.mjb_go_normalize(cs(s), clen(s), C.MJB_MALFORMED_REPLACE, C.int(f), &result, nil)

	return takeString(status, &result, s, nil)
}

// NFKCCasefold returns the NFKC_Casefold mapping of s, the closure used to compare identifiers
// caselessly (UAX #31).
func NFKCCasefold(s string) (string, error) {
	var result C.mjb_result

	status := C.mjb_go_nfkc_casefold(cs(s), clen(s), C.MJB_MALFORMED_REPLACE, &result, nil)

	return takeString(status, &result, s, nil)
}

// QuickCheckResult is the answer of a normalization quick check.
type QuickCheckResult int

// The quick check answers.
const (
	// QuickCheckYes means the string is normalized.
	QuickCheckYes QuickCheckResult = C.MJB_QC_YES
	// QuickCheckNo means the string is not normalized.
	QuickCheckNo QuickCheckResult = C.MJB_QC_NO
	// QuickCheckMaybe means the quick check cannot tell; normalize to find out.
	QuickCheckMaybe QuickCheckResult = C.MJB_QC_MAYBE
)

// String returns "Yes", "No", or "Maybe".
func (q QuickCheckResult) String() string {
	switch q {
	case QuickCheckYes:
		return "Yes"
	case QuickCheckNo:
		return "No"
	case QuickCheckMaybe:
		return "Maybe"
	}

	return "QuickCheckResult(?)"
}

// QuickCheck runs the UAX #15 quick check of s for the form f.
func QuickCheck(s string, f Form) (QuickCheckResult, error) {
	var value C.int

	if err := check(C.mjb_go_quick_check(cs(s), clen(s), C.int(f), &value), nil); err != nil {
		return QuickCheckNo, err
	}

	return QuickCheckResult(value), nil
}

// IsNormalized reports whether s is in the normalization form f. It runs the quick check and
// normalizes only when the quick check cannot tell.
func IsNormalized(s string, f Form) (bool, error) {
	answer, err := QuickCheck(s, f)

	if err != nil {
		return false, err
	}

	switch answer {
	case QuickCheckYes:
		return true, nil
	case QuickCheckNo:
		return false, nil
	}

	normalized, err := Normalize(s, f)

	return err == nil && normalized == s, err
}

// Locale is a casing locale. The zero value, [LocaleRoot], applies the default (root) casing
// rules.
type Locale int

// LocaleRoot is the default casing locale, with no language-specific rules.
const LocaleRoot Locale = C.MJB_LOCALE_NOT_SET

// ParseLocale returns the casing locale of a BCP 47 language tag, such as "tr" or "lt-LT". A
// well-formed tag of a language that the library does not know returns [LocaleRoot]. An
// ill-formed tag returns [ErrInvalidArgument].
func ParseLocale(tag string) (Locale, error) {
	id, err := parseTag(tag)

	if err != nil {
		return LocaleRoot, err
	}

	return Locale(id.locale), nil
}

// Code returns the ISO 639-1 code of the locale, such as "tr", or "" for [LocaleRoot].
func (l Locale) Code() string {
	code := C.mjb_locale_code(C.mjb_locale(l))

	if code == nil {
		return ""
	}

	return C.GoString(code)
}

// String returns the ISO 639-1 code of the locale, or "und" for [LocaleRoot].
func (l Locale) String() string {
	if code := l.Code(); code != "" {
		return code
	}

	return "und"
}

func mapCase(s string, kind C.int, locale Locale) (string, error) {
	var result C.mjb_result

	status := C.mjb_go_map_case(cs(s), clen(s), C.MJB_MALFORMED_REPLACE, kind, C.int(locale),
		&result, nil)

	return takeString(status, &result, s, nil)
}

// ToUpper returns the full uppercase mapping of s, with the rules of locale: ToUpper("ß",
// LocaleRoot) is "SS", and "i" maps to "İ" in Turkish.
func ToUpper(s string, locale Locale) (string, error) {
	return mapCase(s, C.MJB_CASE_UPPER, locale)
}

// ToLower returns the full lowercase mapping of s, with the rules of locale, including the final
// sigma rule.
func ToLower(s string, locale Locale) (string, error) {
	return mapCase(s, C.MJB_CASE_LOWER, locale)
}

// ToTitle returns s with the first cased character of each word titlecased and the rest
// lowercased, with words found by UAX #29 word boundaries and the rules of locale.
func ToTitle(s string, locale Locale) (string, error) {
	return mapCase(s, C.MJB_CASE_TITLE, locale)
}

// Casefold returns the full case folding of s (CaseFolding.txt statuses C and F), which can make
// it longer: "ß" folds to "ss".
func Casefold(s string) (string, error) {
	return mapCase(s, C.MJB_CASE_CASEFOLD, LocaleRoot)
}

// CasefoldSimple returns the simple case folding of s (statuses C and S), which maps each
// character to one character.
func CasefoldSimple(s string) (string, error) {
	return mapCase(s, C.MJB_CASE_CASEFOLD_SIMPLE, LocaleRoot)
}

// CaselessMode is a caseless matching relation of the Unicode Standard (D144-D147).
type CaselessMode int

// The caseless matching relations.
const (
	// CaselessCanonical is canonical caseless matching (D145), the zero value.
	CaselessCanonical CaselessMode = C.MJB_CASELESS_CANONICAL
	// CaselessUnnormalized compares the case foldings without normalizing (D144).
	CaselessUnnormalized CaselessMode = C.MJB_CASELESS_UNNORMALIZED
	// CaselessCompatibility is compatibility caseless matching (D146).
	CaselessCompatibility CaselessMode = C.MJB_CASELESS_COMPATIBILITY
	// CaselessIdentifier is identifier caseless matching (D147), with NFKC_Casefold.
	CaselessIdentifier CaselessMode = C.MJB_CASELESS_IDENTIFIER
)

// CaselessEqual reports whether a and b match caselessly under mode: "Straße" and "STRASSE" do.
func CaselessEqual(a, b string, mode CaselessMode) (bool, error) {
	var matches C.bool

	status := C.mjb_go_caseless_match(cs(a), clen(a), cs(b), clen(b), C.MJB_MALFORMED_REPLACE,
		C.int(mode), &matches, nil, nil)

	if err := check(status, nil); err != nil {
		return false, err
	}

	return bool(matches), nil
}

// FilterFlags selects the transformations of [Filter]. Combine them with |.
type FilterFlags int

// The filters.
const (
	// FilterNone leaves the text as it is.
	FilterNone FilterFlags = C.MJB_FILTER_NONE
	// FilterNormalize converts the text to NFC.
	FilterNormalize FilterFlags = C.MJB_FILTER_NORMALIZE
	// FilterSpaces replaces every whitespace character with U+0020.
	FilterSpaces FilterFlags = C.MJB_FILTER_SPACES
	// FilterCollapseSpaces replaces each run of whitespace with one U+0020.
	FilterCollapseSpaces FilterFlags = C.MJB_FILTER_COLLAPSE_SPACES
	// FilterControls removes Cc control characters other than tab, line feed, vertical tab, form
	// feed, and carriage return.
	FilterControls FilterFlags = C.MJB_FILTER_CONTROLS
	// FilterNumeric replaces decimal digits of every script with ASCII digits.
	FilterNumeric FilterFlags = C.MJB_FILTER_NUMERIC
	// FilterLimitCombining keeps at most four consecutive combining marks, which defuses
	// "Zalgo" text while keeping ordinary accents and stacked marks.
	FilterLimitCombining FilterFlags = C.MJB_FILTER_LIMIT_COMBINING
)

// Filter applies the transformations selected by flags to s. It returns s itself when nothing
// changes.
func Filter(s string, flags FilterFlags) (string, error) {
	var result C.mjb_result

	status := C.mjb_go_filter(cs(s), clen(s), C.MJB_MALFORMED_REPLACE, C.int(flags), &result,
		nil)

	return takeString(status, &result, s, nil)
}

// WidthProfile chooses the terminal width of East Asian Width Ambiguous characters.
type WidthProfile int

// The width profiles.
const (
	// WidthNarrow counts ambiguous characters as one cell, the zero value.
	WidthNarrow WidthProfile = C.MJB_TERMINAL_WIDTH_NARROW
	// WidthEastAsian counts ambiguous characters as two cells, as East Asian terminals do.
	WidthEastAsian WidthProfile = C.MJB_TERMINAL_WIDTH_EAST_ASIAN
)

// TerminalWidth returns the number of terminal cells that s occupies, grapheme by grapheme:
// "日本" is 4 and "👨‍👩‍👧" is 2.
func TerminalWidth(s string, profile WidthProfile) int {
	var width C.size_t

	mustOK(C.mjb_go_terminal_width(cs(s), clen(s), C.int(profile), &width))

	return int(width)
}

// TruncateToWidth returns the longest prefix of s, made of whole graphemes, that fits in
// maxColumns terminal cells.
func TruncateToWidth(s string, profile WidthProfile, maxColumns int) string {
	if maxColumns <= 0 {
		return ""
	}

	length := C.mjb_go_prefix_length_for_width(cs(s), clen(s), 0, C.int(profile),
		C.size_t(maxColumns))

	return s[:min(int(length), len(s))]
}

// IdentifierProfile is a UAX #31 identifier profile.
type IdentifierProfile int

// The identifier profiles.
const (
	// IdentifierDefault requires NFC and ID_Start / ID_Continue, the zero value.
	IdentifierDefault IdentifierProfile = C.MJB_IDENTIFIER_DEFAULT
	// IdentifierNFKC requires NFKC and XID_Start / XID_Continue.
	IdentifierNFKC IdentifierProfile = C.MJB_IDENTIFIER_NFKC
)

// IsIdentifier reports whether s is a UAX #31 identifier under profile.
func IsIdentifier(s string, profile IdentifierProfile) bool {
	return bool(C.mjb_go_is_identifier(cs(s), clen(s), C.int(profile)))
}
