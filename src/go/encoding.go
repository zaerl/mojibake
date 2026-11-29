// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

// Encoding is a Unicode encoding scheme.
type Encoding int

// The encodings. UTF16 and UTF32 without an endianness read a byte order mark, and default to big
// endian without one.
const (
	EncodingUnknown Encoding = C.MJB_ENC_UNKNOWN
	ASCII           Encoding = C.MJB_ENC_ASCII
	UTF8            Encoding = C.MJB_ENC_UTF_8
	UTF16           Encoding = C.MJB_ENC_UTF_16
	UTF16BE         Encoding = C.MJB_ENC_UTF_16BE
	UTF16LE         Encoding = C.MJB_ENC_UTF_16LE
	UTF32           Encoding = C.MJB_ENC_UTF_32
	UTF32BE         Encoding = C.MJB_ENC_UTF_32BE
	UTF32LE         Encoding = C.MJB_ENC_UTF_32LE
)

// String returns the name of the encoding, such as "UTF-16LE".
func (e Encoding) String() string {
	switch e {
	case ASCII:
		return "ASCII"
	case UTF8:
		return "UTF-8"
	case UTF16:
		return "UTF-16"
	case UTF16BE:
		return "UTF-16BE"
	case UTF16LE:
		return "UTF-16LE"
	case UTF32:
		return "UTF-32"
	case UTF32BE:
		return "UTF-32BE"
	case UTF32LE:
		return "UTF-32LE"
	}

	return "unknown"
}

// Convert converts data from one encoding to another. Ill-formed input is handled by policy:
// with [MalformedStop] it returns a *[MalformedInputError].
func Convert(data []byte, from, to Encoding, policy Malformed) ([]byte, error) {
	var result C.mjb_result
	var diagnostic C.mjb_diagnostic

	status := C.mjb_go_convert(cb(data), clen(data), C.int(from), C.int(policy), C.int(to),
		&result, &diagnostic)

	return takeBytes(status, &result, data, &diagnostic)
}

// Decode converts data in the encoding to a UTF-8 string.
func Decode(data []byte, encoding Encoding, policy Malformed) (string, error) {
	var result C.mjb_result
	var diagnostic C.mjb_diagnostic

	status := C.mjb_go_convert(cb(data), clen(data), C.int(encoding), C.int(policy),
		C.MJB_ENC_UTF_8, &result, &diagnostic)

	return takeString(status, &result, string(data), &diagnostic)
}

// Encode converts a string to the encoding. Ill-formed UTF-8 in s is replaced with U+FFFD.
func Encode(s string, encoding Encoding) ([]byte, error) {
	var result C.mjb_result

	status := C.mjb_go_convert(cs(s), clen(s), C.MJB_ENC_UTF_8, C.MJB_MALFORMED_REPLACE,
		C.int(encoding), &result, nil)

	return takeBytes(status, &result, []byte(s), nil)
}

// Validate reports whether data is well-formed in the encoding. It returns nil, or a
// *[MalformedInputError] that locates the first ill-formed subsequence.
func Validate(data []byte, encoding Encoding) error {
	var diagnostic C.mjb_diagnostic

	return check(C.mjb_go_validate(cb(data), clen(data), C.int(encoding), &diagnostic),
		&diagnostic)
}

// CodepointCount returns the number of codepoints in data, handling ill-formed input by policy.
func CodepointCount(data []byte, encoding Encoding, policy Malformed) (int, error) {
	var count C.size_t
	var diagnostic C.mjb_diagnostic

	status := C.mjb_go_codepoint_count(cb(data), clen(data), C.int(encoding), C.int(policy),
		&count, &diagnostic)

	if err := check(status, &diagnostic); err != nil {
		return 0, err
	}

	return int(count), nil
}

// DetectEncoding guesses the encoding of data. A byte order mark wins: a UTF-16 or UTF-32 BOM
// gives [UTF16] or [UTF32], so that decoding with the answer consumes the BOM (a UTF-32LE BOM is
// also a UTF-16LE BOM followed by U+0000; this reports UTF-32). Without a BOM, well-formed UTF-8,
// ASCII included, gives [UTF8]. Anything else, and empty input, gives [EncodingUnknown].
func DetectEncoding(data []byte) Encoding {
	detected := C.mjb_go_detect_encoding(cb(data), clen(data))

	switch {
	case detected&C.MJB_ENC_UTF_32 != 0:
		return UTF32
	case detected&C.MJB_ENC_UTF_16 != 0:
		return UTF16
	case detected&(C.MJB_ENC_UTF_8|C.MJB_ENC_ASCII) != 0:
		return UTF8
	}

	return EncodingUnknown
}
