// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

package mojibake

/*
#include "shim.h"
*/
import "C"

// ConfusableSkeleton returns the UTS #39 skeleton of s: two strings are confusable when their
// skeletons are equal. It returns [ErrFeatureNotEnabled] when the library is built with the
// mojibake_no_security tag.
func ConfusableSkeleton(s string) (string, error) {
	var result C.mjb_result

	return takeString(C.mjb_go_confusable_skeleton(cs(s), clen(s), &result), &result, s, nil)
}

// IsConfusable reports whether a and b are visually confusable (UTS #39), such as "paypal" and
// "pаypal" with a Cyrillic а.
func IsConfusable(a, b string) (bool, error) {
	var confusable C.bool

	if err := check(C.mjb_go_confusable_match(cs(a), clen(a), cs(b), clen(b), &confusable),
		nil); err != nil {
		return false, err
	}

	return bool(confusable), nil
}

// ScriptSetKind is the shape of a UTS #39 resolved script set.
type ScriptSetKind int

// The resolved script set kinds.
const (
	// ScriptSetEmpty means that no script resolves the string: it is mixed-script.
	ScriptSetEmpty ScriptSetKind = C.MJB_SCRIPT_SET_EMPTY
	// ScriptSetResolved means that the returned scripts resolve the string.
	ScriptSetResolved ScriptSetKind = C.MJB_SCRIPT_SET_RESOLVED
	// ScriptSetAll means that every script resolves the string, as for "123".
	ScriptSetAll ScriptSetKind = C.MJB_SCRIPT_SET_ALL
)

// ResolvedScripts returns the UTS #39 resolved script set of s. The scripts are returned only for
// [ScriptSetResolved]. A string is mixed-script when the kind is [ScriptSetEmpty].
func ResolvedScripts(s string) ([]Script, ScriptSetKind, error) {
	var kind C.int
	var status C.mjb_status

	scripts := readScripts(func(scripts *C.mjb_script, count *C.size_t) C.mjb_status {
		status = C.mjb_go_resolved_script_set(cs(s), clen(s), scripts, count, &kind)
		return status
	})

	if status != C.MJB_STATUS_OK {
		return nil, ScriptSetEmpty, Status(status)
	}

	if ScriptSetKind(kind) != ScriptSetResolved {
		scripts = nil
	}

	return scripts, ScriptSetKind(kind), nil
}
