// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

// HangulCompose composes a leading consonant, a vowel, and an optional trailing consonant (0 for
// none) into a precomposed syllable (Unicode 3.12), and reports whether they form one.
func HangulCompose(leading, vowel, trailing rune) (rune, bool) {
	var syllable C.mjb_codepoint

	if C.mjb_hangul_syllable_compose(codepoint(leading), codepoint(vowel), codepoint(trailing),
		&syllable) != C.MJB_STATUS_OK {
		return 0, false
	}

	return rune(syllable), true
}

// HangulDecompose splits a precomposed syllable into its jamo. trailing is 0 for a syllable with
// no trailing consonant.
func HangulDecompose(syllable rune) (leading, vowel, trailing rune, ok bool) {
	var jamo [3]C.mjb_codepoint

	if C.mjb_hangul_syllable_decompose(codepoint(syllable), &jamo[0]) != C.MJB_STATUS_OK {
		return 0, 0, 0, false
	}

	return rune(jamo[0]), rune(jamo[1]), rune(jamo[2]), true
}

// HangulSyllableName returns the name of a precomposed syllable, such as "HANGUL SYLLABLE GA",
// or "" for another codepoint. The name is derived arithmetically, so it is available without
// the character-name data.
func HangulSyllableName(syllable rune) string {
	var buffer [32]C.char

	if C.mjb_hangul_syllable_name(codepoint(syllable), &buffer[0],
		C.size_t(len(buffer))) != C.MJB_STATUS_OK {
		return ""
	}

	return field(buffer[:])
}

// IsHangulSyllable reports whether r is one of the 11,172 precomposed syllables.
func IsHangulSyllable(r rune) bool {
	return bool(C.mjb_codepoint_is_hangul_syllable(codepoint(r)))
}

// IsHangulJamo reports whether r is a conjoining jamo.
func IsHangulJamo(r rune) bool { return bool(C.mjb_codepoint_is_hangul_jamo(codepoint(r))) }

// IsHangulLeadingJamo reports whether r is a leading consonant jamo (L).
func IsHangulLeadingJamo(r rune) bool {
	return bool(C.mjb_codepoint_is_hangul_leading_jamo(codepoint(r)))
}

// IsHangulVowelJamo reports whether r is a vowel jamo (V).
func IsHangulVowelJamo(r rune) bool {
	return bool(C.mjb_codepoint_is_hangul_vowel_jamo(codepoint(r)))
}

// IsHangulTrailingJamo reports whether r is a trailing consonant jamo (T).
func IsHangulTrailingJamo(r rune) bool {
	return bool(C.mjb_codepoint_is_hangul_trailing_jamo(codepoint(r)))
}
