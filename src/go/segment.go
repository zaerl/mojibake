// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

import "iter"

// segments yields the pieces of s between the boundaries that next reports. next returns the
// break type at the position it stores, and MJB_BT_NOT_SET at the end.
func segments(s string, next func() (C.int, int)) iter.Seq[string] {
	return func(yield func(string) bool) {
		start := 0

		for {
			kind, position := next()

			if kind == C.MJB_BT_NOT_SET {
				break
			}

			position = min(position, len(s))

			if kind != C.MJB_BT_NO_BREAK && position > start {
				if !yield(s[start:position]) {
					return
				}

				start = position
			}
		}

		// Yield whatever follows the last reported boundary.
		if start < len(s) {
			yield(s[start:])
		}
	}
}

// Graphemes returns an iterator over the extended grapheme clusters of s (UAX #29): the
// user-perceived characters, such as "é" written as e and a combining accent, or a family emoji.
func Graphemes(s string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if s == "" {
			return
		}

		var state C.mjb_grapheme_break_state

		segments(s, func() (C.int, int) {
			kind := C.mjb_go_grapheme_break_next(cs(s), clen(s), &state)
			return kind, int(state.position)
		})(yield)
	}
}

// Words returns an iterator over the UAX #29 word segments of s. Spaces and punctuation are
// segments of their own: "Hello, world" is "Hello", ",", " ", "world".
func Words(s string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if s == "" {
			return
		}

		var state C.mjb_word_break_state

		segments(s, func() (C.int, int) {
			kind := C.mjb_go_word_break_next(cs(s), clen(s), &state)
			return kind, int(state.position)
		})(yield)
	}
}

// Sentences returns an iterator over the UAX #29 sentences of s, each with its trailing spaces.
func Sentences(s string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if s == "" {
			return
		}

		var state C.mjb_sentence_break_state

		segments(s, func() (C.int, int) {
			kind := C.mjb_go_sentence_break_next(cs(s), clen(s), &state)
			return kind, int(state.position)
		})(yield)
	}
}

func segmentCount(s string, kind C.int) int {
	var count C.size_t

	mustOK(C.mjb_go_segment_count(cs(s), clen(s), kind, &count))

	return int(count)
}

// GraphemeCount returns the number of extended grapheme clusters in s.
func GraphemeCount(s string) int {
	return segmentCount(s, 0)
}

// WordCount returns the number of UAX #29 words in s, not counting spaces and punctuation.
func WordCount(s string) int {
	return segmentCount(s, 1)
}

// SentenceCount returns the number of UAX #29 sentences in s.
func SentenceCount(s string) int {
	return segmentCount(s, 2)
}

func prefix(s string, kind C.int, count int) string {
	if count <= 0 {
		return ""
	}

	length := C.mjb_go_prefix_length(cs(s), clen(s), kind, C.size_t(count))

	return s[:min(int(length), len(s))]
}

// GraphemePrefix returns the first count grapheme clusters of s, or s if it has fewer. Use it to
// shorten text without splitting a user-perceived character.
func GraphemePrefix(s string, count int) string {
	return prefix(s, 0, count)
}

// WordPrefix returns the first count UAX #29 word segments of s, or s if it has fewer.
func WordPrefix(s string, count int) string {
	return prefix(s, 1, count)
}

// LineBreak is a line-break opportunity (UAX #14).
type LineBreak struct {
	// Offset is the byte offset where the next line would start.
	Offset int
	// Mandatory is true for a required break, such as after a newline.
	Mandatory bool
}

// LineBreaks returns an iterator over the line-break opportunities of s (UAX #14). The end of
// the text is always a break opportunity.
func LineBreaks(s string) iter.Seq[LineBreak] {
	return func(yield func(LineBreak) bool) {
		if s == "" {
			return
		}

		var state C.mjb_line_break_state

		for {
			kind := C.mjb_go_line_break_next(cs(s), clen(s), &state)
			position := min(int(state.position), len(s))

			switch kind {
			case C.MJB_BT_NOT_SET:
				return
			case C.MJB_BT_MANDATORY:
				if !yield(LineBreak{Offset: position, Mandatory: true}) {
					return
				}
			case C.MJB_BT_ALLOWED:
				if position > 0 && !yield(LineBreak{Offset: position}) {
					return
				}
			}
		}
	}
}
