// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

// Package mojibake is Unicode text processing for Go: normalization, locale-aware casing and
// caseless matching, grapheme, word, sentence, and line segmentation, terminal width, character
// properties and names, encoding conversion with malformed-input policies, the bidirectional
// algorithm, DUCET collation, UTS #46 IDNA, UTS #39 confusables and script sets, text filters,
// UAX #31 identifiers, and UTS #51 emoji sequences.
//
// It wraps Mojibake (https://github.com/zaerl/mojibake), a self-contained Unicode library written
// in C11. cgo compiles the C sources together with the package, so all you need is a C compiler:
// no system library and no data files to ship.
//
// # Strings
//
// Go strings may hold any bytes. Functions that take a string decode it as UTF-8 and replace each
// maximal ill-formed subsequence with U+FFFD, as a range loop does, so their output is always
// valid UTF-8. Use [Validate] or [Decode] with [MalformedStop] to reject ill-formed input instead.
//
// Transforms such as [Normalize] return their input unchanged, without copying it, when the C
// library reports that it is already in the requested form.
//
// # Optional features
//
// Character names, collation, IDNA, and the UTS #39 security data are compiled in by default.
// Build with the tags mojibake_no_names, mojibake_no_collation, mojibake_no_idna, or
// mojibake_no_security to leave them out. Without names, [Name] and [Character] return a
// placeholder such as "Codepoint U+00E9"; the functions that need the other features return
// [ErrFeatureNotEnabled].
package mojibake

/*
#cgo CFLAGS: -std=c11 -I${SRCDIR}/..
#include "shim.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// Status is a status code of the C library. The non-zero values are errors, comparable with
// [errors.Is].
type Status int

// The errors that the library reports.
const (
	ErrInvalidArgument   Status = C.MJB_STATUS_INVALID_ARGUMENT
	ErrInvalidEncoding   Status = C.MJB_STATUS_INVALID_ENCODING
	ErrInvalidCodepoint  Status = C.MJB_STATUS_INVALID_CODEPOINT
	ErrInvalidForm       Status = C.MJB_STATUS_INVALID_FORM
	ErrUnsupported       Status = C.MJB_STATUS_UNSUPPORTED
	ErrNoMemory          Status = C.MJB_STATUS_NO_MEMORY
	ErrOverflow          Status = C.MJB_STATUS_OVERFLOW
	ErrMalformedInput    Status = C.MJB_STATUS_MALFORMED_INPUT
	ErrOutputTooSmall    Status = C.MJB_STATUS_OUTPUT_TOO_SMALL
	ErrNotFound          Status = C.MJB_STATUS_NOT_FOUND
	ErrFeatureNotEnabled Status = C.MJB_STATUS_FEATURE_NOT_ENABLED
)

// Error returns the library's message for the status, such as "Invalid argument".
func (s Status) Error() string {
	return C.GoString(C.mjb_status_message(C.mjb_status(s)))
}

// TextError is the reason that a code-unit sequence is ill-formed.
type TextError int

// The reasons for ill-formed input.
const (
	TextErrorNone                   TextError = C.MJB_TEXT_ERROR_NONE
	TextErrorNonASCII               TextError = C.MJB_TEXT_ERROR_NON_ASCII
	TextErrorInvalidLeadingByte     TextError = C.MJB_TEXT_ERROR_INVALID_LEADING_BYTE
	TextErrorUnexpectedContinuation TextError = C.MJB_TEXT_ERROR_UNEXPECTED_CONTINUATION
	TextErrorMissingContinuation    TextError = C.MJB_TEXT_ERROR_MISSING_CONTINUATION
	TextErrorOverlongSequence       TextError = C.MJB_TEXT_ERROR_OVERLONG_SEQUENCE
	TextErrorSurrogate              TextError = C.MJB_TEXT_ERROR_SURROGATE
	TextErrorOutOfRange             TextError = C.MJB_TEXT_ERROR_OUT_OF_RANGE
	TextErrorTruncatedSequence      TextError = C.MJB_TEXT_ERROR_TRUNCATED_SEQUENCE
	TextErrorTruncatedCodeUnit      TextError = C.MJB_TEXT_ERROR_TRUNCATED_CODE_UNIT
	TextErrorUnpairedSurrogate      TextError = C.MJB_TEXT_ERROR_UNPAIRED_SURROGATE
)

// MalformedInputError reports where the first ill-formed subsequence of an input is. It matches
// [ErrMalformedInput] with [errors.Is].
type MalformedInputError struct {
	// Reason is why the subsequence is ill-formed.
	Reason TextError
	// Offset is the byte offset of the subsequence in the input.
	Offset int
	// Length is the byte length of the subsequence.
	Length int
	// CodeUnitOffset is the offset of the subsequence in code units of the input encoding.
	CodeUnitOffset int
}

func (e *MalformedInputError) Error() string {
	return fmt.Sprintf("%s at byte %d", ErrMalformedInput.Error(), e.Offset)
}

// Unwrap returns [ErrMalformedInput].
func (e *MalformedInputError) Unwrap() error {
	return ErrMalformedInput
}

// Malformed is the policy for ill-formed input when decoding.
type Malformed int

// The malformed-input policies.
const (
	// MalformedStop reports a *[MalformedInputError].
	MalformedStop Malformed = C.MJB_MALFORMED_STOP
	// MalformedReplace emits one U+FFFD per maximal ill-formed subsequence.
	MalformedReplace Malformed = C.MJB_MALFORMED_REPLACE
	// MalformedSkip discards maximal ill-formed subsequences.
	MalformedSkip Malformed = C.MJB_MALFORMED_SKIP
)

// Version returns the Mojibake library version, such as "0.9.0".
func Version() string {
	return C.GoString(C.mjb_version())
}

// VersionNumber returns the library version as a number, MAJOR << 8 | MINOR << 4 | REVISION, such
// as 0x90 for 0.9.0.
func VersionNumber() uint {
	return uint(C.mjb_version_number())
}

// UnicodeVersion returns the Unicode version of the library's data, such as "18.0.0".
func UnicodeVersion() string {
	return C.GoString(C.mjb_unicode_version())
}

// check turns a status into an error. A diagnostic, when given, details ErrMalformedInput.
func check(status C.mjb_status, diagnostic *C.mjb_diagnostic) error {
	switch status {
	case C.MJB_STATUS_OK:
		return nil
	case C.MJB_STATUS_MALFORMED_INPUT:
		if diagnostic != nil && diagnostic.error != C.MJB_TEXT_ERROR_NONE {
			return &MalformedInputError{
				Reason:         TextError(diagnostic.error),
				Offset:         int(diagnostic.byte_offset),
				Length:         int(diagnostic.byte_length),
				CodeUnitOffset: int(diagnostic.code_unit_offset),
			}
		}
	}

	return Status(status)
}

// cs returns the data pointer of a string for a call. C only reads it during the call.
func cs(s string) *C.char {
	return (*C.char)(unsafe.Pointer(unsafe.StringData(s)))
}

// cb returns the data pointer of a byte slice for a call. C only reads it during the call.
func cb(b []byte) *C.char {
	return (*C.char)(unsafe.Pointer(unsafe.SliceData(b)))
}

func clen[T ~string | ~[]byte](value T) C.size_t {
	return C.size_t(len(value))
}

// takeString copies an owned result into a Go string and frees it. A borrowed result means the
// input was already in the requested form, so the input is returned.
func takeString(status C.mjb_status, result *C.mjb_result, input string,
	diagnostic *C.mjb_diagnostic) (string, error) {
	if err := check(status, diagnostic); err != nil {
		freeResult(result)
		return "", err
	}

	if !result.owned {
		return input, nil
	}

	output := string(cBytes(result.output, result.output_size))
	freeResult(result)

	return output, nil
}

// takeBytes is takeString for byte output. A borrowed result returns a copy of the input.
func takeBytes(status C.mjb_status, result *C.mjb_result, input []byte,
	diagnostic *C.mjb_diagnostic) ([]byte, error) {
	if err := check(status, diagnostic); err != nil {
		freeResult(result)
		return nil, err
	}

	if !result.owned {
		return append([]byte(nil), input...), nil
	}

	output := append([]byte(nil), cBytes(result.output, result.output_size)...)
	freeResult(result)

	return output, nil
}

// cBytes views C memory as a byte slice, without copying it.
func cBytes(data *C.char, size C.size_t) []byte {
	if size == 0 {
		return nil
	}

	return unsafe.Slice((*byte)(unsafe.Pointer(data)), int(size))
}

func freeResult(result *C.mjb_result) {
	if result.owned {
		_ = C.mjb_result_free(result)
	}
}

// mustOK panics when a call that cannot fail on any input reports an error. The library fails on
// such calls only when it cannot allocate memory, which Go treats as fatal.
func mustOK(status C.mjb_status) {
	if status != C.MJB_STATUS_OK {
		panic(errors.New("mojibake: " + Status(status).Error()))
	}
}
