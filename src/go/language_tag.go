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

// LanguageTag is a well-formed BCP 47 language tag (RFC 5646), split into its subtags.
type LanguageTag struct {
	// Language is the primary language subtag, such as "sr", or "" for a private-use or
	// grandfathered tag.
	Language string
	// Extlangs are the extended language subtags, such as ["yue"] in "zh-yue".
	Extlangs []string
	// Script is the ISO 15924 script subtag, such as "Latn", or "".
	Script string
	// Region is the ISO 3166-1 or UN M.49 region subtag, such as "RS" or "419", or "".
	Region string
	// Variants are the variant subtags, such as ["rozaj", "biske"].
	Variants []string
	// Extensions are the extensions, in order: "u-ca-gregory" is {'u', "ca-gregory"}.
	Extensions []Extension
	// PrivateUse are the private-use subtags after "x", such as ["phonebk"].
	PrivateUse []string
	// Grandfathered is the tag itself when it is one of the grandfathered tags of RFC 5646,
	// such as "i-klingon", or "".
	Grandfathered string
	// Locale is the casing locale of the language, or [LocaleRoot] when it has none.
	Locale Locale
}

// Extension is a BCP 47 extension: a singleton and its subtags.
type Extension struct {
	Singleton byte
	Value     string
}

// ParseLanguageTag parses a BCP 47 language tag. Matching is case-insensitive, and the subtags
// are returned in their canonical case. An ill-formed tag returns [ErrInvalidArgument].
func ParseLanguageTag(tag string) (LanguageTag, error) {
	id, err := parseTag(tag)

	if err != nil {
		return LanguageTag{}, err
	}

	result := LanguageTag{
		Language:      field(id.language[:]),
		Extlangs:      subtags(field(id.extlang[:])),
		Script:        field(id.script[:]),
		Region:        field(id.region[:]),
		Variants:      subtags(field(id.variant[:])),
		Extensions:    extensions(field(id.extensions[:])),
		Grandfathered: field(id.grandfathered[:]),
		Locale:        Locale(id.locale),
	}

	// The private-use field starts with the "x" singleton.
	if private := subtags(field(id.private_use[:])); len(private) > 1 {
		result.PrivateUse = private[1:]
	}

	return result, nil
}

// Extension returns the value of the extension with the singleton, ignoring ASCII case, and
// whether there is one.
func (t LanguageTag) Extension(singleton byte) (string, bool) {
	singleton |= 0x20

	for _, extension := range t.Extensions {
		if extension.Singleton == singleton {
			return extension.Value, true
		}
	}

	return "", false
}

func parseTag(tag string) (C.mjb_locale_id, error) {
	var id C.mjb_locale_id

	return id, check(C.mjb_go_locale_parse(cs(tag), clen(tag), &id), nil)
}

// field reads a NUL-terminated fixed-size C string.
func field(chars []C.char) string {
	bytes := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(chars))), len(chars))

	for i, b := range bytes {
		if b == 0 {
			return string(bytes[:i])
		}
	}

	return string(bytes)
}

func subtags(value string) []string {
	if value == "" {
		return nil
	}

	return strings.Split(value, "-")
}

// extensions splits "u-ca-gregory-t-ja" into its extensions. A singleton is the only subtag of
// one character, because extension subtags are 2 to 8 characters long.
func extensions(value string) []Extension {
	var result []Extension

	for _, subtag := range subtags(value) {
		if len(subtag) == 1 {
			result = append(result, Extension{Singleton: subtag[0]})
		} else if len(result) > 0 {
			last := &result[len(result)-1]

			if last.Value != "" {
				last.Value += "-"
			}

			last.Value += subtag
		}
	}

	return result
}
