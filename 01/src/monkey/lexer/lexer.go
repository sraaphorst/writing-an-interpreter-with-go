// lexer/lexer.go

package lexer

import "monkey/token"

type Lexer struct {
	input        string
	position     int  // current position in input (points to current char)
	readPosition int  // current reading position in input (zfter current char)
	ch           byte // current char under examination
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	switch l.ch {
	case '=':
		tok = newToken(token.ASSIGN, l.ch)
	case ';':
		tok = newToken(token.SEMICOLON, l.ch)
	case '(':
		tok = newToken(token.LPAREN, l.ch)
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case '+':
		tok = newToken(token.PLUS, l.ch)
	case '{':
		tok = newToken(token.LBRACE, l.ch)
	case '}':
		tok = newToken(token.RBRACE, l.ch)
	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if isLetter(l.ch) {
			// Populate the tok if possible, reading the identifier from the lexer.
			tok.Literal = l.readIdentifier()

			// The type returned is the keyword type if a keyword is entered; otherwise,
			// it is an IDENT.
			tok.Type = token.LookupIdent(tok.Literal)
			return tok
		} else {
			tok = newToken(token.ILLEGAL, l.ch)
		}
	}
	l.readChar()
	return tok
}

/**
 * Give us the next character and advance our position in the input string.
 * If we've reached the end og input, set ch to 0, the ASCII code for the NUL character
 *   to signify that either we haven't read anything yet or we've reached the end of file.
 * If we haven't reached the end of input yet, it sets l.ch to the next character by accessing
 *   l.input[l.readPosition].
 *
 * Aft that, l.position is updated to the just used l.readPosition and l.readPosition is incremented
 * by one.  That way, l.readPosition always points to the next position where we're going to read
 * from next and l.position always points to the position where we last read.
 *
 * The lexer only supports ASCII characters instead of the full Unicode range as this lets us keep
 * things simple and concentrate on the essential parts of our interpreter. In order to fully support
 * Unicode / UTF-8, we would need to change l.ch from a byte to a rune and change the way we read
 * the next characters, since they could be multiple bytes wide.
 *
 * Supporting full Unicode is left as an exercise to the reader.
 */
func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition += 1
}

/**
 * Note that the (l *Lexer) is basically the equivalent of this in other languages.
 */
func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func newToken(tokenType token.TokenType, ch byte) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch)}
}
