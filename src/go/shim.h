/**
 * The Mojibake library
 *
 * This file is distributed under the MIT License. See LICENSE for details.
 */

// C helpers for the Go package. Every Go file that calls the library includes this header in its
// cgo preamble; the functions are static inline, so each preamble gets its own copy.
//
// The cgo pointer rules forbid Go memory that holds Go pointers from being passed to C. A Go
// string or byte slice is passed as a pointer and a length, and the mjb_text that points to it is
// built here, on the C stack. When a transform borrows its input (mjb_result.owned is false), the
// helper clears the output pointer before returning, so no Go pointer is ever stored into Go memory
// by C. The Go side then reuses its own input.

#ifndef MJB_GO_SHIM_H
#define MJB_GO_SHIM_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#include "../mojibake.h"

static inline mjb_text mjb_go_text(const char *buffer, size_t length, int encoding) {
    mjb_text text;

    // A Go empty string or slice may have a NULL data pointer.
    text.buffer = length == 0 ? "" : buffer;
    text.byte_length = length;
    text.encoding = (mjb_encoding)encoding;

    return text;
}

static inline mjb_text mjb_go_utf8(const char *buffer, size_t length) {
    return mjb_go_text(buffer, length, MJB_ENC_UTF_8);
}

static inline mjb_status mjb_go_detach(mjb_status status, mjb_result *result) {
    if(!result->owned) {
        result->output = NULL;
    }

    return status;
}

// Transforms

static inline mjb_status mjb_go_normalize(const char *s, size_t n, int policy, int form,
    mjb_result *result, mjb_diagnostic *diagnostic) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_go_detach(mjb_normalize(&text, (mjb_malformed_policy)policy, (mjb_normalization)form,
                             MJB_ENC_UTF_8, result, diagnostic),
        result);
}

static inline mjb_status mjb_go_nfkc_casefold(const char *s, size_t n, int policy,
    mjb_result *result, mjb_diagnostic *diagnostic) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_go_detach(mjb_nfkc_casefold(&text, (mjb_malformed_policy)policy, MJB_ENC_UTF_8,
                             result, diagnostic),
        result);
}

static inline mjb_status mjb_go_quick_check(const char *s, size_t n, int form, int *quick_check) {
    mjb_text text = mjb_go_utf8(s, n);
    mjb_quick_check_result value = MJB_QC_NO;
    mjb_status status = mjb_normalization_quick_check(&text, (mjb_normalization)form, &value);
    *quick_check = (int)value;

    return status;
}

static inline mjb_status mjb_go_filter(const char *s, size_t n, int policy, int flags,
    mjb_result *result, mjb_diagnostic *diagnostic) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_go_detach(mjb_filter(&text, (mjb_malformed_policy)policy, (mjb_filter_flags)flags,
                             MJB_ENC_UTF_8, result, diagnostic),
        result);
}

static inline mjb_status mjb_go_map_case(const char *s, size_t n, int policy, int type, int locale,
    mjb_result *result, mjb_diagnostic *diagnostic) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_go_detach(mjb_map_case(&text, (mjb_malformed_policy)policy, (mjb_map_case_type)type,
                             (mjb_locale)locale, MJB_ENC_UTF_8, result, diagnostic),
        result);
}

static inline mjb_status mjb_go_caseless_match(const char *a, size_t an, const char *b, size_t bn,
    int policy, int mode, bool *matches, mjb_diagnostic *first, mjb_diagnostic *second) {
    mjb_text x = mjb_go_utf8(a, an);
    mjb_text y = mjb_go_utf8(b, bn);

    return mjb_caseless_match(&x, &y, (mjb_malformed_policy)policy, (mjb_caseless_mode)mode,
        matches, first, second);
}

// Encodings

static inline mjb_status mjb_go_convert(const char *s, size_t n, int input_encoding, int policy,
    int output_encoding, mjb_result *result, mjb_diagnostic *diagnostic) {
    mjb_text text = mjb_go_text(s, n, input_encoding);

    return mjb_go_detach(mjb_convert_encoding(&text, (mjb_malformed_policy)policy,
                             (mjb_encoding)output_encoding, result, diagnostic),
        result);
}

static inline mjb_status mjb_go_validate(const char *s, size_t n, int encoding,
    mjb_diagnostic *diagnostic) {
    mjb_text text = mjb_go_text(s, n, encoding);

    return mjb_validate_encoding(&text, diagnostic);
}

static inline mjb_status mjb_go_codepoint_count(const char *s, size_t n, int encoding, int policy,
    size_t *count, mjb_diagnostic *diagnostic) {
    mjb_text text = mjb_go_text(s, n, encoding);

    return mjb_codepoint_count(&text, (mjb_malformed_policy)policy, count, diagnostic);
}

static inline int mjb_go_detect_encoding(const char *s, size_t n) {
    return (int)mjb_detect_encoding(n == 0 ? "" : s, n);
}

// Segmentation and width

static inline int mjb_go_grapheme_break_next(const char *s, size_t n,
    mjb_grapheme_break_state *state) {
    mjb_text text = mjb_go_utf8(s, n);

    return (int)mjb_grapheme_break_next(&text, state);
}

static inline int mjb_go_word_break_next(const char *s, size_t n, mjb_word_break_state *state) {
    mjb_text text = mjb_go_utf8(s, n);

    return (int)mjb_word_break_next(&text, state);
}

static inline int mjb_go_sentence_break_next(const char *s, size_t n,
    mjb_sentence_break_state *state) {
    mjb_text text = mjb_go_utf8(s, n);

    return (int)mjb_sentence_break_next(&text, state);
}

static inline int mjb_go_line_break_next(const char *s, size_t n, mjb_line_break_state *state) {
    mjb_text text = mjb_go_utf8(s, n);

    return (int)mjb_line_break_next(&text, state);
}

// kind: 0 graphemes, 1 words, 2 sentences
static inline mjb_status mjb_go_segment_count(const char *s, size_t n, int kind, size_t *count) {
    mjb_text text = mjb_go_utf8(s, n);

    switch(kind) {
        case 0:
            return mjb_grapheme_count(&text, MJB_MALFORMED_REPLACE, count, NULL);
        case 1:
            return mjb_word_count(&text, MJB_MALFORMED_REPLACE, count, NULL);
        default:
            return mjb_sentence_count(&text, MJB_MALFORMED_REPLACE, count, NULL);
    }
}

// kind: 0 graphemes, 1 words
static inline size_t mjb_go_prefix_length(const char *s, size_t n, int kind, size_t count) {
    mjb_text text = mjb_go_utf8(s, n);

    return kind == 0 ? mjb_grapheme_prefix_length(&text, count) :
                       mjb_word_prefix_length(&text, count);
}

// kind: 0 graphemes, 1 words
static inline size_t mjb_go_prefix_length_for_width(const char *s, size_t n, int kind, int profile,
    size_t columns) {
    mjb_text text = mjb_go_utf8(s, n);

    return kind == 0 ?
        mjb_grapheme_prefix_length_for_width(&text, (mjb_terminal_width_profile)profile, columns) :
        mjb_word_prefix_length_for_width(&text, (mjb_terminal_width_profile)profile, columns);
}

static inline mjb_status mjb_go_terminal_width(const char *s, size_t n, int profile,
    size_t *width) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_terminal_width(&text, MJB_MALFORMED_REPLACE, (mjb_terminal_width_profile)profile,
        width, NULL);
}

// Identifiers, emoji, locales

static inline bool mjb_go_is_identifier(const char *s, size_t n, int profile) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_is_identifier(&text, (mjb_identifier_profile)profile);
}

static inline mjb_status mjb_go_emoji_sequence_info(const char *s, size_t n,
    mjb_emoji_sequence *sequence) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_emoji_sequence_info(&text, sequence);
}

static inline bool mjb_go_is_emoji_sequence(const char *s, size_t n) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_is_emoji_sequence(&text);
}

static inline bool mjb_go_is_rgi_emoji(const char *s, size_t n) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_is_rgi_emoji(&text);
}

static inline mjb_status mjb_go_locale_parse(const char *s, size_t n, mjb_locale_id *locale) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_locale_parse(&text, locale);
}

// Bidirectional text

static inline mjb_status mjb_go_bidi_resolve(const char *s, size_t n, int direction,
    mjb_bidi_paragraph *paragraph) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_bidi_resolve(&text, (mjb_direction)direction, paragraph);
}

// The Go side copies the resolved characters and frees the C paragraph at once; the line
// functions rebuild a paragraph view over the copy, which C only reads during the call.
static inline mjb_bidi_paragraph mjb_go_bidi_view(const mjb_bidi_char *chars, size_t count,
    uint8_t level, int direction) {
    mjb_bidi_paragraph paragraph;

    paragraph.chars = (mjb_bidi_char *)chars;
    paragraph.count = count;
    paragraph.paragraph_level = level;
    paragraph.direction = (mjb_direction)direction;

    return paragraph;
}

static inline mjb_status mjb_go_bidi_reorder_line(const mjb_bidi_char *chars, size_t count,
    uint8_t level, int direction, size_t start, size_t end, size_t *order) {
    mjb_bidi_paragraph paragraph = mjb_go_bidi_view(chars, count, level, direction);

    return mjb_bidi_reorder_line(&paragraph, start, end, order);
}

static inline mjb_status mjb_go_bidi_line_runs(const mjb_bidi_char *chars, size_t count,
    uint8_t level, int direction, const size_t *order, size_t order_count, mjb_bidi_run *runs,
    size_t *run_count) {
    mjb_bidi_paragraph paragraph = mjb_go_bidi_view(chars, count, level, direction);

    return mjb_bidi_line_runs(&paragraph, order, order_count, runs, run_count);
}

// Collation

static inline mjb_status mjb_go_collation_compare(const char *a, size_t an, const char *b,
    size_t bn, int weighting, int strength, int *order) {
    mjb_text x = mjb_go_utf8(a, an);
    mjb_text y = mjb_go_utf8(b, bn);

    return mjb_collation_compare(&x, &y, MJB_MALFORMED_REPLACE,
        (mjb_collation_variable_weighting)weighting, (mjb_collation_strength)strength, order, NULL,
        NULL);
}

static inline mjb_status mjb_go_collation_key(const char *s, size_t n, int weighting, int strength,
    mjb_result *result) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_go_detach(mjb_collation_key(&text, MJB_MALFORMED_REPLACE,
                             (mjb_collation_variable_weighting)weighting,
                             (mjb_collation_strength)strength, result, NULL),
        result);
}

// IDNA

static inline mjb_status mjb_go_idna(const char *s, size_t n, bool to_ascii, uint32_t *errors,
    mjb_result *result) {
    mjb_text text = mjb_go_utf8(s, n);
    mjb_idna_info info;
    mjb_status status;

    info.errors = 0;
    status = to_ascii ? mjb_idna_to_ascii(&text, MJB_ENC_UTF_8, &info, result) :
                        mjb_idna_to_unicode(&text, MJB_ENC_UTF_8, &info, result);
    *errors = info.errors;

    return mjb_go_detach(status, result);
}

// Security

static inline mjb_status mjb_go_confusable_skeleton(const char *s, size_t n, mjb_result *result) {
    mjb_text text = mjb_go_utf8(s, n);

    return mjb_go_detach(mjb_confusable_skeleton(&text, MJB_ENC_UTF_8, result), result);
}

static inline mjb_status mjb_go_confusable_match(const char *a, size_t an, const char *b, size_t bn,
    bool *confusable) {
    mjb_text x = mjb_go_utf8(a, an);
    mjb_text y = mjb_go_utf8(b, bn);

    return mjb_confusable_match(&x, &y, MJB_MALFORMED_REPLACE, confusable, NULL, NULL);
}

static inline mjb_status mjb_go_resolved_script_set(const char *s, size_t n, mjb_script *scripts,
    size_t *count, int *kind) {
    mjb_text text = mjb_go_utf8(s, n);
    mjb_script_set_kind value = MJB_SCRIPT_SET_EMPTY;
    mjb_status status = mjb_resolved_script_set(&text, scripts, count, &value);
    *kind = (int)value;

    return status;
}

#endif // MJB_GO_SHIM_H
