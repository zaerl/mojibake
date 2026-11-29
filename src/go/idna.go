// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

import "strings"

// IDNAErrors is a set of UTS #46 processing errors. Processing can produce a best-effort domain
// with errors; never use a ToASCII result with errors for a DNS lookup.
type IDNAErrors uint32

// The UTS #46 errors.
const (
	IDNAErrorPunycode     IDNAErrors = C.MJB_IDNA_ERROR_PUNYCODE
	IDNAErrorEmptyLabel   IDNAErrors = C.MJB_IDNA_ERROR_EMPTY_LABEL
	IDNAErrorHyphen       IDNAErrors = C.MJB_IDNA_ERROR_HYPHEN
	IDNAErrorNotNFC       IDNAErrors = C.MJB_IDNA_ERROR_NOT_NFC
	IDNAErrorLeadingMark  IDNAErrors = C.MJB_IDNA_ERROR_LEADING_MARK
	IDNAErrorDisallowed   IDNAErrors = C.MJB_IDNA_ERROR_DISALLOWED
	IDNAErrorSTD3         IDNAErrors = C.MJB_IDNA_ERROR_STD3
	IDNAErrorContextJ     IDNAErrors = C.MJB_IDNA_ERROR_CONTEXTJ
	IDNAErrorBidi         IDNAErrors = C.MJB_IDNA_ERROR_BIDI
	IDNAErrorLabelLength  IDNAErrors = C.MJB_IDNA_ERROR_LABEL_LENGTH
	IDNAErrorDomainLength IDNAErrors = C.MJB_IDNA_ERROR_DOMAIN_LENGTH
)

var idnaErrorNames = []struct {
	flag IDNAErrors
	name string
}{
	{IDNAErrorPunycode, "punycode"},
	{IDNAErrorEmptyLabel, "empty-label"},
	{IDNAErrorHyphen, "hyphen"},
	{IDNAErrorNotNFC, "not-nfc"},
	{IDNAErrorLeadingMark, "leading-mark"},
	{IDNAErrorDisallowed, "disallowed"},
	{IDNAErrorSTD3, "std3"},
	{IDNAErrorContextJ, "contextj"},
	{IDNAErrorBidi, "bidi"},
	{IDNAErrorLabelLength, "label-length"},
	{IDNAErrorDomainLength, "domain-length"},
}

// String lists the errors separated by "|", such as "hyphen|bidi", or "none".
func (e IDNAErrors) String() string {
	if e == 0 {
		return "none"
	}

	var names []string

	for _, entry := range idnaErrorNames {
		if e&entry.flag != 0 {
			names = append(names, entry.name)
		}
	}

	return strings.Join(names, "|")
}

// Error makes a non-empty set usable as an error.
func (e IDNAErrors) Error() string {
	return "IDNA errors: " + e.String()
}

func idna(domain string, toASCII bool) (string, IDNAErrors, error) {
	var result C.mjb_result
	var errors C.uint32_t

	status := C.mjb_go_idna(cs(domain), clen(domain), C.bool(toASCII), &errors, &result)
	output, err := takeString(status, &result, domain, nil)

	return output, IDNAErrors(errors), err
}

// IDNAToASCII applies UTS #46 ToASCII to a domain name with nontransitional processing:
// "bücher.de" is "xn--bcher-kva.de". A non-zero [IDNAErrors] means the domain is invalid and
// the result is only a best effort. It returns [ErrFeatureNotEnabled] when the library is built
// with the mojibake_no_idna tag.
func IDNAToASCII(domain string) (string, IDNAErrors, error) {
	return idna(domain, true)
}

// IDNAToUnicode applies UTS #46 ToUnicode to a domain name: "xn--bcher-kva.de" is "bücher.de".
func IDNAToUnicode(domain string) (string, IDNAErrors, error) {
	return idna(domain, false)
}
