// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

// EmojiProperties are the UTS #51 emoji properties of a codepoint.
type EmojiProperties struct {
	Emoji                bool
	Presentation         bool
	Modifier             bool
	ModifierBase         bool
	Component            bool
	ExtendedPictographic bool
}

// EmojiPropertiesOf returns the emoji properties of r.
func EmojiPropertiesOf(r rune) EmojiProperties {
	var raw C.mjb_emoji_properties

	if C.mjb_codepoint_emoji_properties(codepoint(r), &raw) != C.MJB_STATUS_OK {
		return EmojiProperties{}
	}

	return EmojiProperties{
		Emoji:                bool(raw.emoji),
		Presentation:         bool(raw.presentation),
		Modifier:             bool(raw.modifier),
		ModifierBase:         bool(raw.modifier_base),
		Component:            bool(raw.component),
		ExtendedPictographic: bool(raw.extended_pictographic),
	}
}

// IsEmoji reports whether r has the Emoji property. Note that digits, "#", and "*" do.
func IsEmoji(r rune) bool { return bool(C.mjb_codepoint_is_emoji(codepoint(r))) }

// IsEmojiPresentation reports whether r is displayed as an emoji by default.
func IsEmojiPresentation(r rune) bool {
	return bool(C.mjb_codepoint_is_emoji_presentation(codepoint(r)))
}

// IsEmojiModifier reports whether r is a skin-tone modifier.
func IsEmojiModifier(r rune) bool { return bool(C.mjb_codepoint_is_emoji_modifier(codepoint(r))) }

// IsEmojiModifierBase reports whether r can take a skin-tone modifier.
func IsEmojiModifierBase(r rune) bool {
	return bool(C.mjb_codepoint_is_emoji_modifier_base(codepoint(r)))
}

// IsEmojiComponent reports whether r is an Emoji_Component.
func IsEmojiComponent(r rune) bool {
	return bool(C.mjb_codepoint_is_emoji_component(codepoint(r)))
}

// IsExtendedPictographic reports whether r is Extended_Pictographic.
func IsExtendedPictographic(r rune) bool {
	return bool(C.mjb_codepoint_is_extended_pictographic(codepoint(r)))
}

// EmojiSequenceType is the kind of a UTS #51 emoji sequence.
type EmojiSequenceType int

// The emoji sequence kinds.
const (
	EmojiSequenceNone           EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_NONE
	EmojiSequenceBasic          EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_BASIC
	EmojiSequenceKeycap         EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_KEYCAP
	EmojiSequenceFlag           EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_FLAG
	EmojiSequenceTag            EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_TAG
	EmojiSequenceModifier       EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_MODIFIER
	EmojiSequenceZWJ            EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_ZWJ
	EmojiSequenceTextVariation  EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_TEXT_VARIATION
	EmojiSequenceEmojiVariation EmojiSequenceType = C.MJB_EMOJI_SEQUENCE_EMOJI_VARIATION
)

// String returns the name of the kind, such as "zwj".
func (t EmojiSequenceType) String() string {
	switch t {
	case EmojiSequenceBasic:
		return "basic"
	case EmojiSequenceKeycap:
		return "keycap"
	case EmojiSequenceFlag:
		return "flag"
	case EmojiSequenceTag:
		return "tag"
	case EmojiSequenceModifier:
		return "modifier"
	case EmojiSequenceZWJ:
		return "zwj"
	case EmojiSequenceTextVariation:
		return "text-variation"
	case EmojiSequenceEmojiVariation:
		return "emoji-variation"
	}

	return "none"
}

// EmojiQualification is the UTS #51 qualification status of an emoji sequence.
type EmojiQualification int

// The qualification statuses.
const (
	EmojiQualificationNone               EmojiQualification = C.MJB_EMOJI_QUALIFICATION_NONE
	EmojiQualificationComponent          EmojiQualification = C.MJB_EMOJI_QUALIFICATION_COMPONENT
	EmojiQualificationFullyQualified     EmojiQualification = C.MJB_EMOJI_QUALIFICATION_FULLY_QUALIFIED
	EmojiQualificationMinimallyQualified EmojiQualification = C.MJB_EMOJI_QUALIFICATION_MINIMALLY_QUALIFIED
	EmojiQualificationUnqualified        EmojiQualification = C.MJB_EMOJI_QUALIFICATION_UNQUALIFIED
)

// String returns the status as in emoji-test.txt, such as "fully-qualified".
func (q EmojiQualification) String() string {
	switch q {
	case EmojiQualificationComponent:
		return "component"
	case EmojiQualificationFullyQualified:
		return "fully-qualified"
	case EmojiQualificationMinimallyQualified:
		return "minimally-qualified"
	case EmojiQualificationUnqualified:
		return "unqualified"
	}

	return "none"
}

// EmojiSequence describes an emoji sequence.
type EmojiSequence struct {
	Type          EmojiSequenceType
	Qualification EmojiQualification
	// Codepoints is the number of codepoints in the sequence.
	Codepoints int
}

// EmojiSequenceOf classifies s, which must be exactly one emoji sequence, and reports whether it
// is one.
func EmojiSequenceOf(s string) (EmojiSequence, bool) {
	var raw C.mjb_emoji_sequence

	if C.mjb_go_emoji_sequence_info(cs(s), clen(s), &raw) != C.MJB_STATUS_OK ||
		raw._type == C.MJB_EMOJI_SEQUENCE_NONE {
		return EmojiSequence{}, false
	}

	return EmojiSequence{
		Type:          EmojiSequenceType(raw._type),
		Qualification: EmojiQualification(raw.qualification),
		Codepoints:    int(raw.codepoint_count),
	}, true
}

// IsEmojiSequence reports whether s is exactly one well-formed emoji sequence (UTS #51 ED-17).
func IsEmojiSequence(s string) bool {
	return bool(C.mjb_go_is_emoji_sequence(cs(s), clen(s)))
}

// IsRGIEmoji reports whether s is exactly one Recommended for General Interchange emoji.
func IsRGIEmoji(s string) bool {
	return bool(C.mjb_go_is_rgi_emoji(cs(s), clen(s)))
}
