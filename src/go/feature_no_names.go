// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

//go:build mojibake_no_names

package mojibake

// Build without the character names.

// #cgo CFLAGS: -DMJB_FEATURE_CHARACTER_NAMES=0
import "C"
