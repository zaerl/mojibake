// The Mojibake library
//
// This file is distributed under the MIT License. See LICENSE for details.

// A standalone module, so the example stays out of the published github.com/zaerl/mojibake
// module. An application requires the published module instead of replacing it.
module github.com/zaerl/mojibake/examples/go

go 1.23

require github.com/zaerl/mojibake v0.0.0

replace github.com/zaerl/mojibake => ../..
