// token/token.go

package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	// Signifies a token or character we don't know about.
	ILLEGAL = "ILLEGAL"

	// End-of-file: parser should stop.
	EOF = "EOF"

	// Identifiers + literals
	IDENT = "IDENT" // add, foobar, x, y, ...
	INT   = "INT"

	// Operators
	ASSIGN   = "="
	PLUS     = "+"
	MINUS    = "-"
	BANG     = "!"
	SLASH    = "/"
	ASTERISK = "*"

	LT     = "<"
	GT     = ">"
	EQ     = "=="
	NOT_EQ = "!="
	// Delimiters
	SEMICOLON = ";"
	COMMA     = ","

	LPAREN = "("
	RPAREN = ")"
	LBRACE = "{"
	RBRACE = "}"

	// Keywords
	FUNCTION = "FUNCTION"
	LET      = "LET"
	TRUE     = "TRUE"
	FALSE    = "FALSE"
	IF       = "IF"
	ELSE     = "ELSE"
	RETURN   = "RETURN"
)

// A map mapping keywords to their token type.
var keywords = map[string]TokenType{
	"fn":     FUNCTION,
	"let":    LET,
	"true":   TRUE,
	"false":  FALSE,
	"if":     IF,
	"else":   ELSE,
	"return": RETURN,
}

// A lookup for identifiers: if a keyword is encountered, the keyword is returned.
// Otherwise, IDENT is returned.
func LookupIdent(ident string) TokenType {
	// Look up ident in keywords: if it exists, assign the value to tok and set ok to true.
	// Otherwise, ok is false, in which case, we return IDENT.
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
