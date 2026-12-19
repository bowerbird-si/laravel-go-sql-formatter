// Ported from doctrine/sql-formatter 1.5.4 (MIT License).
// https://github.com/doctrine/sql-formatter

package sqlformatter

import (
	"maps"
	"strings"
)

// Highlight category keys matching PHP's Doctrine\SqlFormatter\Highlighter,
// HtmlHighlighter, and CliHighlighter constants.
const (
	// HighlightBoundary matches Highlighter::HIGHLIGHT_BOUNDARY.
	HighlightBoundary = "boundary"
	// HighlightWord matches Highlighter::HIGHLIGHT_WORD.
	HighlightWord = "word"
	// HighlightBacktickQuote matches Highlighter::HIGHLIGHT_BACKTICK_QUOTE.
	HighlightBacktickQuote = "backtickQuote"
	// HighlightQuote matches Highlighter::HIGHLIGHT_QUOTE.
	HighlightQuote = "quote"
	// HighlightReserved matches Highlighter::HIGHLIGHT_RESERVED.
	HighlightReserved = "reserved"
	// HighlightNumber matches Highlighter::HIGHLIGHT_NUMBER.
	HighlightNumber = "number"
	// HighlightVariable matches Highlighter::HIGHLIGHT_VARIABLE.
	HighlightVariable = "variable"
	// HighlightComment matches Highlighter::HIGHLIGHT_COMMENT.
	HighlightComment = "comment"
	// HighlightError matches Highlighter::HIGHLIGHT_ERROR.
	HighlightError = "error"

	// HighlightPre matches HtmlHighlighter::HIGHLIGHT_PRE.
	HighlightPre = "pre"

	// HighlightFunctions matches CliHighlighter::HIGHLIGHT_FUNCTIONS.
	HighlightFunctions = "functions"
)

// TokenTypeToHighlight maps a [TokenType] to its highlight category key,
// matching PHP's Highlighter::TOKEN_TYPE_TO_HIGHLIGHT. Returns ("", false) for
// unmapped token types such as [TokenWhitespace].
func TokenTypeToHighlight(tokenType TokenType) (string, bool) {
	switch tokenType {
	case TokenBoundary:
		return HighlightBoundary, true
	case TokenWord:
		return HighlightWord, true
	case TokenBacktickQuote:
		return HighlightBacktickQuote, true
	case TokenQuote:
		return HighlightQuote, true
	case TokenReserved, TokenReservedToplevel, TokenReservedNewline:
		return HighlightReserved, true
	case TokenNumber:
		return HighlightNumber, true
	case TokenVariable:
		return HighlightVariable, true
	case TokenComment, TokenBlockComment:
		return HighlightComment, true
	default:
		return "", false
	}
}

// Highlighter styles SQL tokens and final output for [Formatter]. It
// corresponds to PHP's Doctrine\SqlFormatter\Highlighter interface.
type Highlighter interface {
	// HighlightToken styles a single token (PHP's Highlighter::highlightToken()).
	HighlightToken(tokenType TokenType, value string) string
	// HighlightError styles a token that caused a formatting error (PHP's
	// Highlighter::highlightError()).
	HighlightError(value string) string
	// HighlightErrorMessage styles a warning or error message (PHP's
	// Highlighter::highlightErrorMessage()).
	HighlightErrorMessage(value string) string
	// Output wraps or finalizes the formatted or highlighted SQL string (PHP's
	// Highlighter::output()).
	Output(output string) string
}

// NullHighlighter leaves SQL tokens unstyled. It corresponds to PHP's
// Doctrine\SqlFormatter\NullHighlighter.
type NullHighlighter struct{}

// NewNullHighlighter returns a [NullHighlighter].
func NewNullHighlighter() *NullHighlighter {
	return &NullHighlighter{}
}

// HighlightToken returns value unchanged.
func (*NullHighlighter) HighlightToken(_ TokenType, value string) string {
	return value
}

// HighlightError returns value unchanged.
func (*NullHighlighter) HighlightError(value string) string {
	return value
}

// HighlightErrorMessage prefixes value with a single space, matching PHP's
// NullHighlighter::highlightErrorMessage().
func (*NullHighlighter) HighlightErrorMessage(value string) string {
	return " " + value
}

// Output returns output unchanged.
func (*NullHighlighter) Output(output string) string {
	return output
}

type htmlConfig struct {
	attributes map[string]string
	usePre     bool
}

// HTMLOption configures an [HTMLHighlighter].
type HTMLOption func(*htmlConfig)

// WithHTMLAttributes merges custom HTML attribute strings (keyed by Highlight*
// constants) over the defaults of [HTMLHighlighter], matching the
// $htmlAttributes argument of PHP's HtmlHighlighter::__construct().
func WithHTMLAttributes(attrs map[string]string) HTMLOption {
	cloned := maps.Clone(attrs)
	return func(cfg *htmlConfig) {
		maps.Copy(cfg.attributes, cloned)
	}
}

// WithHTMLAttribute sets a single HTML attribute string on [HTMLHighlighter].
func WithHTMLAttribute(key, value string) HTMLOption {
	return func(cfg *htmlConfig) {
		cfg.attributes[key] = value
	}
}

// WithUsePre controls whether [HTMLHighlighter.Output] wraps the result in a
// <pre> element (default true), matching the $usePre parameter of PHP's
// HtmlHighlighter::__construct().
func WithUsePre(usePre bool) HTMLOption {
	return func(cfg *htmlConfig) {
		cfg.usePre = usePre
	}
}

// HTMLHighlighter renders SQL tokens as HTML <span> elements with PHP-parity
// HTML 4.01 entity escaping and optional <pre> wrapping. It corresponds to
// PHP's Doctrine\SqlFormatter\HtmlHighlighter.
//
// Custom HTML attribute values passed via [WithHTMLAttributes] or
// [WithHTMLAttribute] are inserted verbatim into tags, matching upstream; treat
// them as trusted configuration.
type HTMLHighlighter struct {
	attributes map[string]string
	usePre     bool
}

// NewHTMLHighlighter constructs an [HTMLHighlighter] with doctrine/sql-formatter
// default inline styles and <pre> wrapping enabled unless overridden by opts.
func NewHTMLHighlighter(opts ...HTMLOption) *HTMLHighlighter {
	cfg := htmlConfig{
		attributes: map[string]string{
			HighlightQuote:         `style="color: blue;"`,
			HighlightBacktickQuote: `style="color: purple;"`,
			HighlightReserved:      `style="font-weight:bold;"`,
			HighlightBoundary:      "",
			HighlightNumber:        `style="color: green;"`,
			HighlightWord:          `style="color: #333;"`,
			HighlightError:         `style="background-color: red;"`,
			HighlightComment:       `style="color: #aaa;"`,
			HighlightVariable:      `style="color: orange;"`,
			HighlightPre:           `style="color: black; background-color: white;"`,
		},
		usePre: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &HTMLHighlighter{
		attributes: cfg.attributes,
		usePre:     cfg.usePre,
	}
}

// Attributes returns the configured HTML attribute string for tokenType, or
// ("", false) when tokenType has no highlight mapping (PHP's
// HtmlHighlighter::attributes()).
func (h *HTMLHighlighter) Attributes(tokenType TokenType) (string, bool) {
	if h == nil {
		return "", false
	}
	key, ok := TokenTypeToHighlight(tokenType)
	if !ok {
		return "", false
	}
	return h.attributes[key], true
}

// UsePre reports whether [HTMLHighlighter.Output] wraps output in a <pre> tag.
func (h *HTMLHighlighter) UsePre() bool {
	if h == nil {
		return false
	}
	return h.usePre
}

// HighlightToken escapes value identically to PHP's
// htmlentities($value, ENT_COMPAT | ENT_IGNORE, 'UTF-8') and wraps mapped
// tokens in <span> elements. Parentheses boundaries are returned unwrapped.
func (h *HTMLHighlighter) HighlightToken(tokenType TokenType, value string) string {
	escaped := htmlEntitiesCompatIgnore(value)

	if tokenType == TokenBoundary && (escaped == "(" || escaped == ")") {
		return escaped
	}

	attrs, ok := h.Attributes(tokenType)
	if !ok {
		return escaped
	}

	return "<span " + attrs + ">" + escaped + "</span>"
}

// HighlightError escapes value like every other token and wraps it in an
// error <span> preceded by a newline. PHP's HtmlHighlighter::highlightError()
// leaves the value unescaped; this is a documented difference from PHP
// (parity.toml row highlighter.html_error_value). Formatter.Format only
// passes ")" and a constant warning, so formatted output does not change.
func (h *HTMLHighlighter) HighlightError(value string) string {
	var errAttr string
	if h != nil {
		errAttr = h.attributes[HighlightError]
	}
	return "\n<span " + errAttr + ">" + htmlEntitiesCompatIgnore(value) + "</span>"
}

// HighlightErrorMessage escapes value and delegates to
// [HTMLHighlighter.HighlightError].
func (h *HTMLHighlighter) HighlightErrorMessage(value string) string {
	return h.HighlightError(value)
}

// Output trims surrounding PHP default whitespace (" \t\n\r\x00\x0b") and wraps
// the result in a <pre> element when [HTMLHighlighter.UsePre] is true.
func (h *HTMLHighlighter) Output(output string) string {
	trimmed := phpTrim(output)
	if h == nil || !h.usePre {
		return trimmed
	}
	return "<pre " + h.attributes[HighlightPre] + ">" + trimmed + "</pre>"
}

type cliConfig struct {
	escapeSequences map[string]string
}

// CLIOption configures a [CLIHighlighter].
type CLIOption func(*cliConfig)

// WithEscapeSequences merges custom ANSI escape prefixes (keyed by Highlight*
// constants) over the defaults of [CLIHighlighter], matching the
// $escapeSequences argument of PHP's CliHighlighter::__construct().
func WithEscapeSequences(seqs map[string]string) CLIOption {
	cloned := maps.Clone(seqs)
	return func(cfg *cliConfig) {
		maps.Copy(cfg.escapeSequences, cloned)
	}
}

// WithEscapeSequence sets a single ANSI escape prefix on [CLIHighlighter].
func WithEscapeSequence(key, seq string) CLIOption {
	return func(cfg *cliConfig) {
		cfg.escapeSequences[key] = seq
	}
}

// CLIHighlighter wraps SQL tokens in ANSI terminal escape sequences. It
// corresponds to PHP's Doctrine\SqlFormatter\CliHighlighter.
type CLIHighlighter struct {
	escapeSequences map[string]string
}

// NewCLIHighlighter constructs a [CLIHighlighter] with doctrine/sql-formatter
// default ANSI escape sequences unless overridden by opts.
func NewCLIHighlighter(opts ...CLIOption) *CLIHighlighter {
	cfg := cliConfig{
		escapeSequences: map[string]string{
			HighlightQuote:         "\x1b[34;1m",
			HighlightBacktickQuote: "\x1b[35;1m",
			HighlightReserved:      "\x1b[37m",
			HighlightBoundary:      "",
			HighlightNumber:        "\x1b[32;1m",
			HighlightWord:          "",
			HighlightError:         "\x1b[31;1;7m",
			HighlightComment:       "\x1b[30;1m",
			HighlightVariable:      "\x1b[36;1m",
			HighlightFunctions:     "\x1b[37m",
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &CLIHighlighter{escapeSequences: cfg.escapeSequences}
}

// HighlightToken wraps mapped tokens in their configured ANSI escape prefix and
// a trailing reset sequence ("\x1b[0m"), leaving parentheses boundaries and
// unmapped token types unwrapped.
func (h *CLIHighlighter) HighlightToken(tokenType TokenType, value string) string {
	if tokenType == TokenBoundary && (value == "(" || value == ")") {
		return value
	}

	prefix, ok := h.prefix(tokenType)
	if !ok {
		return value
	}

	return prefix + value + "\x1b[0m"
}

func (h *CLIHighlighter) prefix(tokenType TokenType) (string, bool) {
	if h == nil {
		return "", false
	}
	key, ok := TokenTypeToHighlight(tokenType)
	if !ok {
		return "", false
	}
	return h.escapeSequences[key], true
}

// HighlightError formats an error token on a new line wrapped in the error ANSI
// escape sequence, matching PHP's CliHighlighter::highlightError().
func (h *CLIHighlighter) HighlightError(value string) string {
	var errSeq string
	if h != nil {
		errSeq = h.escapeSequences[HighlightError]
	}
	return "\n" + errSeq + value + "\x1b[0m"
}

// HighlightErrorMessage delegates to [CLIHighlighter.HighlightError], matching
// PHP's CliHighlighter::highlightErrorMessage().
func (h *CLIHighlighter) HighlightErrorMessage(value string) string {
	return h.HighlightError(value)
}

// Output appends a trailing newline, matching PHP's CliHighlighter::output().
func (*CLIHighlighter) Output(output string) string {
	return output + "\n"
}

// phpTrim matches PHP's default trim($s) character mask: " \t\n\r\x00\x0b".
func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0b")
}

// phpRTrim matches PHP's default rtrim($s) character mask: " \t\n\r\x00\x0b".
func phpRTrim(s string) string {
	return strings.TrimRight(s, " \t\n\r\x00\x0b")
}
