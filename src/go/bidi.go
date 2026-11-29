// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

import (
	"strings"
	"unsafe"
)

// Direction is a text direction.
type Direction int

// The directions.
const (
	LeftToRight Direction = C.MJB_DIRECTION_LTR
	RightToLeft Direction = C.MJB_DIRECTION_RTL
	// DirectionAuto takes the direction of the first strong character (rules P2 and P3).
	DirectionAuto Direction = C.MJB_DIRECTION_AUTO
)

// String returns "LTR", "RTL", or "auto".
func (d Direction) String() string {
	switch d {
	case LeftToRight:
		return "LTR"
	case RightToLeft:
		return "RTL"
	case DirectionAuto:
		return "auto"
	}

	return "Direction(?)"
}

func directionOfLevel(level uint8) Direction {
	if level%2 == 1 {
		return RightToLeft
	}

	return LeftToRight
}

// BidiChar is a character of a resolved paragraph.
type BidiChar struct {
	Rune rune
	// Offset is the byte offset of the character in the paragraph text.
	Offset int
	// Level is the resolved embedding level: even for left-to-right, odd for right-to-left.
	Level uint8
	// Class is the resolved Bidi_Class.
	Class BidiClass
	// Mirror is the Bidi_Mirroring_Glyph to display at an odd level, such as ")" for "(", or 0.
	Mirror rune
}

// BidiRun is a level run of a reordered line.
type BidiRun struct {
	// VisualStart and VisualEnd are the run's half-open range in the visual order.
	VisualStart int
	VisualEnd   int
	// LogicalStart and LogicalEnd are the half-open range of character indexes it covers.
	LogicalStart int
	LogicalEnd   int
	Level        uint8
	Direction    Direction
}

// Paragraph is a paragraph resolved by the Unicode Bidirectional Algorithm (UAX #9). Character
// positions are indexes into [Paragraph.Chars], not byte offsets.
type Paragraph struct {
	text      string
	chars     []C.mjb_bidi_char
	level     uint8
	direction Direction
}

// NewParagraph resolves the embedding levels of text, one paragraph, with a base direction.
func NewParagraph(text string, direction Direction) (*Paragraph, error) {
	var raw C.mjb_bidi_paragraph

	status := C.mjb_go_bidi_resolve(cs(text), clen(text), C.int(direction), &raw)

	if err := check(status, nil); err != nil {
		C.mjb_bidi_paragraph_free(&raw)
		return nil, err
	}

	paragraph := &Paragraph{
		text:      text,
		level:     uint8(raw.paragraph_level),
		direction: Direction(raw.direction),
	}

	if raw.count > 0 {
		chars := unsafe.Slice(raw.chars, int(raw.count))
		paragraph.chars = append([]C.mjb_bidi_char(nil), chars...)
	}

	C.mjb_bidi_paragraph_free(&raw)

	return paragraph, nil
}

// Text returns the paragraph text.
func (p *Paragraph) Text() string {
	return p.text
}

// Len returns the number of characters in the paragraph.
func (p *Paragraph) Len() int {
	return len(p.chars)
}

// Level returns the paragraph embedding level: 0 for left-to-right, 1 for right-to-left.
func (p *Paragraph) Level() uint8 {
	return p.level
}

// Direction returns the resolved paragraph direction, never [DirectionAuto].
func (p *Paragraph) Direction() Direction {
	return directionOfLevel(p.level)
}

// Levels returns the resolved embedding level of each character.
func (p *Paragraph) Levels() []uint8 {
	levels := make([]uint8, len(p.chars))

	for i := range p.chars {
		levels[i] = uint8(p.chars[i].level)
	}

	return levels
}

// Chars returns the resolved characters.
func (p *Paragraph) Chars() []BidiChar {
	chars := make([]BidiChar, len(p.chars))

	for i, c := range p.chars {
		chars[i] = BidiChar{
			Rune:   rune(c.codepoint),
			Offset: int(c.byte_offset),
			Level:  uint8(c.level),
			Class:  BidiClass(c.resolved_class),
			Mirror: rune(c.mirroring_glyph),
		}
	}

	return chars
}

// ByteRange returns the byte range of the text that the characters [start, end) cover.
func (p *Paragraph) ByteRange(start, end int) (int, int, error) {
	if start < 0 || start > end || end > len(p.chars) {
		return 0, 0, ErrInvalidArgument
	}

	offset := func(index int) int {
		if index >= len(p.chars) {
			return len(p.text)
		}

		return int(p.chars[index].byte_offset)
	}

	return offset(start), offset(end), nil
}

func (p *Paragraph) view() (*C.mjb_bidi_char, C.size_t) {
	if len(p.chars) == 0 {
		return nil, 0
	}

	return &p.chars[0], C.size_t(len(p.chars))
}

// ReorderLine returns the visual order of the line made of the characters [start, end): the
// character index displayed at each position, from left to right (rules L1 and L2).
func (p *Paragraph) ReorderLine(start, end int) ([]int, error) {
	if start < 0 || start > end || end > len(p.chars) {
		return nil, ErrInvalidArgument
	}

	if start == end {
		return []int{}, nil
	}

	order := make([]C.size_t, end-start)
	chars, count := p.view()
	status := C.mjb_go_bidi_reorder_line(chars, count, C.uint8_t(p.level), C.int(p.direction),
		C.size_t(start), C.size_t(end), &order[0])

	if err := check(status, nil); err != nil {
		return nil, err
	}

	result := make([]int, len(order))

	for i, index := range order {
		result[i] = int(index)
	}

	return result, nil
}

// Runs returns the level runs of the line made of the characters [start, end), in visual order.
func (p *Paragraph) Runs(start, end int) ([]BidiRun, error) {
	order, err := p.ReorderLine(start, end)

	if err != nil || len(order) == 0 {
		return []BidiRun{}, err
	}

	raw := make([]C.size_t, len(order))

	for i, index := range order {
		raw[i] = C.size_t(index)
	}

	chars, count := p.view()
	var runCount C.size_t

	status := C.mjb_go_bidi_line_runs(chars, count, C.uint8_t(p.level), C.int(p.direction),
		&raw[0], C.size_t(len(raw)), nil, &runCount)

	if err := check(status, nil); err != nil {
		return nil, err
	}

	if runCount == 0 {
		return []BidiRun{}, nil
	}

	runs := make([]C.mjb_bidi_run, runCount)
	status = C.mjb_go_bidi_line_runs(chars, count, C.uint8_t(p.level), C.int(p.direction),
		&raw[0], C.size_t(len(raw)), &runs[0], &runCount)

	if err := check(status, nil); err != nil {
		return nil, err
	}

	result := make([]BidiRun, 0, int(runCount))

	for _, run := range runs[:runCount] {
		visualStart, visualEnd := int(run.start), int(run.end)

		if visualStart < 0 || visualEnd > len(order) || visualStart > visualEnd {
			return nil, ErrInvalidArgument
		}

		// Rule L2 reverses contiguous logical ranges, so a level run of the visual order covers a
		// contiguous logical range.
		first, last := len(p.chars), 0

		for _, index := range order[visualStart:visualEnd] {
			first = min(first, index)
			last = max(last, index+1)
		}

		if visualStart == visualEnd {
			first = 0
		}

		result = append(result, BidiRun{
			VisualStart:  visualStart,
			VisualEnd:    visualEnd,
			LogicalStart: first,
			LogicalEnd:   last,
			Level:        uint8(run.level),
			Direction:    directionOfLevel(uint8(run.level)),
		})
	}

	return result, nil
}

// Visual returns the line made of the characters [start, end) in display order, with mirrored
// glyphs at odd levels: "abc אבג" displays as "abc גבא".
func (p *Paragraph) Visual(start, end int) (string, error) {
	order, err := p.ReorderLine(start, end)

	if err != nil {
		return "", err
	}

	var builder strings.Builder

	for _, index := range order {
		c := p.chars[index]

		if c.mirroring_glyph != 0 {
			builder.WriteRune(rune(c.mirroring_glyph))
		} else {
			builder.WriteRune(rune(c.codepoint))
		}
	}

	return builder.String(), nil
}
