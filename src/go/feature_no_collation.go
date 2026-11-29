// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

//go:build mojibake_no_collation

package mojibake

// Build without the DUCET collation data.

// #cgo CFLAGS: -DMJB_FEATURE_COLLATION=0
import "C"
