// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

import "slices"

// Strength is the maximum comparison level of the Unicode Collation Algorithm (UTS #10).
type Strength int

// The collation strengths.
const (
	// Primary compares base characters: "a" equals "A" and "á".
	Primary Strength = C.MJB_COLLATION_PRIMARY
	// Secondary adds accents.
	Secondary Strength = C.MJB_COLLATION_SECONDARY
	// Tertiary adds case and other variants.
	Tertiary Strength = C.MJB_COLLATION_TERTIARY
	// Quaternary adds shifted variable elements such as punctuation.
	Quaternary Strength = C.MJB_COLLATION_QUATERNARY
)

// VariableWeighting is how the collation weighs variable elements, such as spaces and
// punctuation.
type VariableWeighting int

// The variable weightings.
const (
	// NonIgnorable keeps the weights of variable elements.
	NonIgnorable VariableWeighting = C.MJB_COLLATION_NON_IGNORABLE
	// Shifted moves variable elements to the fourth level, so "de luge" sorts with "deluge".
	Shifted VariableWeighting = C.MJB_COLLATION_SHIFTED
)

// Collator holds collation options for the root DUCET collation.
type Collator struct {
	Strength          Strength
	VariableWeighting VariableWeighting
}

// DefaultCollator is tertiary strength with non-ignorable variable weighting.
var DefaultCollator = Collator{Strength: Tertiary, VariableWeighting: NonIgnorable}

// Compare compares a and b, returning -1, 0, or +1. It returns [ErrFeatureNotEnabled] when the
// library is built with the mojibake_no_collation tag.
func (c Collator) Compare(a, b string) (int, error) {
	var order C.int

	status := C.mjb_go_collation_compare(cs(a), clen(a), cs(b), clen(b),
		C.int(c.VariableWeighting), C.int(c.Strength), &order)

	if err := check(status, nil); err != nil {
		return 0, err
	}

	return max(-1, min(1, int(order))), nil
}

// SortKey returns the sort key of s: comparing two keys with [bytes.Compare] orders their strings
// as [Collator.Compare] does. Store keys to sort many times or to index a database.
func (c Collator) SortKey(s string) ([]byte, error) {
	var result C.mjb_result

	status := C.mjb_go_collation_key(cs(s), clen(s), C.int(c.VariableWeighting),
		C.int(c.Strength), &result)

	return takeBytes(status, &result, []byte(s), nil)
}

// Sort sorts items in collation order. It computes each sort key once.
func (c Collator) Sort(items []string) error {
	type keyed struct {
		key  string
		item string
	}

	keys := make([]keyed, len(items))

	for i, item := range items {
		key, err := c.SortKey(item)

		if err != nil {
			return err
		}

		keys[i] = keyed{string(key), item}
	}

	slices.SortStableFunc(keys, func(a, b keyed) int {
		switch {
		case a.key < b.key:
			return -1
		case a.key > b.key:
			return 1
		}

		return 0
	})

	for i := range keys {
		items[i] = keys[i].item
	}

	return nil
}

// Collate compares a and b with [DefaultCollator].
func Collate(a, b string) (int, error) {
	return DefaultCollator.Compare(a, b)
}
