// Ported from doctrine/sql-formatter 1.5.4 (MIT License).
// https://github.com/doctrine/sql-formatter

package sqlformatter

import (
	"slices"
	"strings"
)

// TokenType identifies the lexical class of a SQL [Token]. Numeric values match
// PHP's Doctrine\SqlFormatter\Token::TOKEN_TYPE_* constants.
type TokenType int

const (
	// TokenWhitespace matches PHP's Token::TOKEN_TYPE_WHITESPACE (0).
	TokenWhitespace TokenType = 0
	// TokenWord matches PHP's Token::TOKEN_TYPE_WORD (1).
	TokenWord TokenType = 1
	// TokenQuote matches PHP's Token::TOKEN_TYPE_QUOTE (2).
	TokenQuote TokenType = 2
	// TokenBacktickQuote matches PHP's Token::TOKEN_TYPE_BACKTICK_QUOTE (3).
	TokenBacktickQuote TokenType = 3
	// TokenReserved matches PHP's Token::TOKEN_TYPE_RESERVED (4).
	TokenReserved TokenType = 4
	// TokenReservedToplevel matches PHP's Token::TOKEN_TYPE_RESERVED_TOPLEVEL (5).
	TokenReservedToplevel TokenType = 5
	// TokenReservedNewline matches PHP's Token::TOKEN_TYPE_RESERVED_NEWLINE (6).
	TokenReservedNewline TokenType = 6
	// TokenBoundary matches PHP's Token::TOKEN_TYPE_BOUNDARY (7).
	TokenBoundary TokenType = 7
	// TokenComment matches PHP's Token::TOKEN_TYPE_COMMENT (8).
	TokenComment TokenType = 8
	// TokenBlockComment matches PHP's Token::TOKEN_TYPE_BLOCK_COMMENT (9).
	TokenBlockComment TokenType = 9
	// TokenNumber matches PHP's Token::TOKEN_TYPE_NUMBER (10).
	TokenNumber TokenType = 10
	// TokenVariable matches PHP's Token::TOKEN_TYPE_VARIABLE (11).
	TokenVariable TokenType = 11
)

// String returns a human-readable name for the token type.
func (t TokenType) String() string {
	switch t {
	case TokenWhitespace:
		return "whitespace"
	case TokenWord:
		return "word"
	case TokenQuote:
		return "quote"
	case TokenBacktickQuote:
		return "backtick_quote"
	case TokenReserved:
		return "reserved"
	case TokenReservedToplevel:
		return "reserved_toplevel"
	case TokenReservedNewline:
		return "reserved_newline"
	case TokenBoundary:
		return "boundary"
	case TokenComment:
		return "comment"
	case TokenBlockComment:
		return "block_comment"
	case TokenNumber:
		return "number"
	case TokenVariable:
		return "variable"
	default:
		return "unknown"
	}
}

// Token is a single lexical token produced by [Tokenizer]. It corresponds to
// PHP's Doctrine\SqlFormatter\Token.
type Token struct {
	tokenType TokenType
	value     string
}

// NewToken constructs a [Token] with the given type and raw text.
func NewToken(tokenType TokenType, value string) Token {
	return Token{
		tokenType: tokenType,
		value:     value,
	}
}

// Type returns the token's lexical type (PHP's Token::type()).
func (t Token) Type() TokenType {
	return t.tokenType
}

// Value returns the token's raw SQL text (PHP's Token::value()).
func (t Token) Value() string {
	return t.value
}

// IsOfType reports whether the token's type matches any of types (PHP's
// Token::isOfType()).
func (t Token) IsOfType(types ...TokenType) bool {
	return slices.Contains(types, t.tokenType)
}

// HasExtraWhitespace reports whether the token's text contains a space,
// newline, or tab byte (PHP's Token::hasExtraWhitespace()).
func (t Token) HasExtraWhitespace() bool {
	return strings.ContainsAny(t.value, " \n\t")
}

// WithValue returns a copy of the token with value replaced (PHP's
// Token::withValue()).
func (t Token) WithValue(value string) Token {
	return Token{
		tokenType: t.tokenType,
		value:     value,
	}
}

// Cursor iterates forward and backward over a tokenized SQL stream. It
// corresponds to PHP's Doctrine\SqlFormatter\Cursor.
type Cursor struct {
	tokens   []Token
	position int
}

// NewCursor returns a [Cursor] positioned before the first token in tokens.
func NewCursor(tokens []Token) *Cursor {
	return &Cursor{
		tokens:   slices.Clone(tokens),
		position: -1,
	}
}

// Next advances the cursor and returns the next token whose type is not listed
// in except (PHP's Cursor::next()). Returns the zero Token and false when no
// matching token remains.
func (c *Cursor) Next(except ...TokenType) (Token, bool) {
	if c == nil {
		return Token{}, false
	}
	for {
		c.position++
		if c.position < 0 || c.position >= len(c.tokens) {
			return Token{}, false
		}
		tok := c.tokens[c.position]
		if len(except) > 0 && tok.IsOfType(except...) {
			continue
		}
		return tok, true
	}
}

// Previous moves the cursor backward and returns the previous token whose type
// is not listed in except (PHP's Cursor::previous()). Returns the zero Token
// and false when no matching token precedes the current position.
func (c *Cursor) Previous(except ...TokenType) (Token, bool) {
	if c == nil {
		return Token{}, false
	}
	for {
		c.position--
		if c.position < 0 || c.position >= len(c.tokens) {
			return Token{}, false
		}
		tok := c.tokens[c.position]
		if len(except) > 0 && tok.IsOfType(except...) {
			continue
		}
		return tok, true
	}
}

// SubCursor returns a new [Cursor] sharing the same token stream at the
// receiver's current position (PHP's Cursor::subCursor()). Moving the returned
// cursor does not affect the receiver.
func (c *Cursor) SubCursor() *Cursor {
	if c == nil {
		return &Cursor{position: -1}
	}
	return &Cursor{
		tokens:   c.tokens,
		position: c.position,
	}
}
