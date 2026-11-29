// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

//go:build mojibake_no_security

package mojibake

// Build without the UTS #39 security data.

// #cgo CFLAGS: -DMJB_FEATURE_SECURITY=0
import "C"
