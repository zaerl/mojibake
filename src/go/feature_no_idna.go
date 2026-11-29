// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

//go:build mojibake_no_idna

package mojibake

// Build without the IDNA data.

// #cgo CFLAGS: -DMJB_FEATURE_IDNA=0
import "C"
