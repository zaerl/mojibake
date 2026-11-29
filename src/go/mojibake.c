/**
 * The Mojibake library
 *
 * This file is distributed under the MIT License. See LICENSE for details.
 */

// The whole C library as one translation unit, compiled by cgo together with the Go package. The
// sources are the SOURCES list of src/CMakeLists.txt, which TestUnitySources keeps in sync.
// mojibake.c comes first because it defines the global state that the other files declare.

#include "../mojibake.c"
#include "../bidi.c"
#include "../break-line.c"
#include "../break-sentence.c"
#include "../break-word.c"
#include "../buffer.c"
#include "../case.c"
#include "../caseless.c"
#include "../cjk.c"
#include "../codepoint.c"
#include "../collation.c"
#include "../east-asian-width.c"
#include "../emoji.c"
#include "../encoding.c"
#include "../filter.c"
#include "../format.c"
#include "../hangul.c"
#include "../identifier.c"
#include "../idna.c"
#include "../locales.c"
#include "../next.c"
#include "../normalization.c"
#include "../plane.c"
#include "../properties.c"
#include "../punycode.c"
#include "../quick-check.c"
#include "../security.c"
#include "../segmentation.c"
#include "../string.c"
#include "../terminal-width.c"
#include "../unicode-tables.c"
#include "../version.c"
