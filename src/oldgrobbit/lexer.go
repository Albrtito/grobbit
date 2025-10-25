package grobbit

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"unicode"
)

type Position struct {
	Line int
	Col  int
}

func (p Position) String() string {
	return fmt.Sprintf("(%d %d)", p.Line, p.Col)
}

type Error struct {
	Pos Position
	Msg string
}

type ErrorHandler func(pos Position, msg string)

func (e Error) String() string {
	return fmt.Sprintf("Error: '%s' '%s'.", e.Pos, e.Msg)
}

type Token struct {
	Type   TokenType
	Lexeme string
	Pos    Position
}

type Lexer struct {
	reader       *bufio.Reader
	eoi          bool
	ch           rune
	token        Token
	pos          Position
	errorHandler ErrorHandler
}

func (lexer *Lexer) peekRune() (rune, bool) {
	if lexer.eoi {
		return rune(0), true
	}
	r, _, err := lexer.reader.ReadRune()
	if err != nil {
		if err == io.EOF {
			return rune(0), true
		}
		panic(err)
	}
	err = lexer.reader.UnreadRune()
	if err != nil {
		panic(err)
	}
	return r, false
}

func (lexer *Lexer) peekRuneIs(check rune) bool {
	r, err := lexer.peekRune()
	return !err && r == check
}

func (lexer *Lexer) nextRune() {
	if lexer.eoi {
		return
	}
	r, _, err := lexer.reader.ReadRune()
	if err != nil {
		if err == io.EOF {
			lexer.ch, lexer.eoi = rune(0), true
			return
		}
		panic(err)
	}
	if r == '\n' { // NotE: '\r'
		lexer.pos.Line += 1
		lexer.pos.Col = -1
	}
	lexer.pos.Col += 1 // Note line 3
	lexer.ch, lexer.eoi = r, false
}

type pair struct {
	r rune
	t TokenType
}

func (lexer *Lexer) setToken(Tt TokenType, pairs ...pair) {
	if len(pairs) == 0 {
		lexer.token = Token{Tt, string(lexer.ch), lexer.pos}
		lexer.nextRune()
	} else {
		startCh, startPos := lexer.ch, lexer.pos
		lexer.nextRune()
		if !lexer.eoi {
			for _, p := range pairs {
				if lexer.ch == p.r {
					lexer.token = Token{p.t, string(startCh) + string(lexer.ch), startPos}
					lexer.nextRune()
					return
				}
			}
		}
		lexer.token = Token{Tt, string(startCh), startPos}
	}
}

func (lexer *Lexer) resetToken(Tt TokenType) {
	lexer.token = Token{Tt, lexer.token.Lexeme + string(lexer.ch), lexer.token.Pos}
	lexer.nextRune()
}

// Init function initialises the lexical analysis.
func (lexer *Lexer) Init(file *os.File, handler ErrorHandler) {
	lexer.reader = bufio.NewReader(file)
	lexer.eoi = false
	lexer.pos = Position{1, 0}
	lexer.errorHandler = handler
	lexer.nextRune()
}

func isDelimiter(r rune) bool {
	switch r {
	case ' ', '\n', '\t', '\r',
		';', ',', '(', ')', '{', '}', '[', ']',
		'+', '-', '*', '/', '%',
		'&', '|', '^', '=', '!', '<', '>', ':', '.', '~':
		return true
	}
	return false
}

func (lexer *Lexer) readNumber() {
	lexeme := ""
	startPos := lexer.pos

	// Identify ints
	for !lexer.eoi && (lexer.ch >= '0' && lexer.ch <= '9') {
		lexeme += string(lexer.ch)
		lexer.nextRune()
	}

	tokenType := TtInt

	// Identify floats
	if lexer.ch == '.' {
		if r, eof := lexer.peekRune(); !eof && (r >= '0' && r <= '9') {
			tokenType = TtFloat
			lexeme += string(lexer.ch)
			lexer.nextRune()
			for !lexer.eoi && (lexer.ch >= '0' && lexer.ch <= '9') {
				lexeme += string(lexer.ch)
				lexer.nextRune()
			}
		}
	}
	if lexer.ch == '.'  {
		lexeme += string(lexer.ch)
		tokenType = TtFloat
		lexer.nextRune()
	}

	lexer.token = Token{tokenType, lexeme, startPos}
}

func (lexer *Lexer) readString() {
	startPos := lexer.pos
	lexeme := string(lexer.ch)

	lexer.nextRune()

	for !lexer.eoi && lexer.ch != '"' && lexer.ch != '\n' {
		if lexer.ch == '\\' {
			lexeme += string(lexer.ch)
			lexer.nextRune()

			if lexer.eoi {
				lexer.errorHandler(startPos, "unterminated string")
				lexer.token = Token{TtUnknown, lexeme, startPos}
				return
			}

			switch lexer.ch {
			case 't', 'n', '\\', '"':
				lexeme += string(lexer.ch)
				lexer.nextRune()
			default:
				lexer.errorHandler(startPos, "invalid escape sequence in string literal")
				lexer.token = Token{TtUnknown, lexeme, startPos}
				return
			}
		} else {
			// Normal unicode character
			lexeme += string(lexer.ch)
			lexer.nextRune()
		}
	}

	// Check for closing "
	if lexer.ch == '"' {
		lexeme += string(lexer.ch)
		lexer.nextRune()
		lexer.token = Token{TtString, lexeme, startPos}
	} else {
		lexer.errorHandler(startPos, "unterminated string")
		lexer.token = Token{TtUnknown, lexeme, startPos}
	}
}

func (lexer *Lexer) readChar() {
	lexeme := string(lexer.ch)
	startPos := lexer.pos

	lexer.nextRune()

	if lexer.eoi || lexer.ch == '\n' || lexer.ch == '\'' {
		lexer.errorHandler(startPos, "empty or invalid char literal")
		lexer.token = Token{TtUnknown, lexeme, startPos}
		return
	}

	// Handle escaped chars
	if lexer.ch == '\\' {
		lexeme += string(lexer.ch)
		lexer.nextRune()

		if lexer.eoi {
			lexer.errorHandler(startPos, "unterminated char literal")
			lexer.token = Token{TtUnknown, lexeme, startPos}
			return
		}

		switch lexer.ch {
		case 't', 'n', '\\', '\'':
			lexeme += string(lexer.ch)
			lexer.nextRune()
		default:
			// Consume entire bad token
			lexeme += string(lexer.ch)
			lexer.nextRune()
			for !lexer.eoi && lexer.ch != '"' && lexer.ch != '\n' {
				lexeme += string(lexer.ch)
				lexer.nextRune()
			}
			if lexer.ch == '"' {
				lexeme += string(lexer.ch)
				lexer.nextRune()
			}
			lexer.errorHandler(startPos, "invalid escape sequence in string literal")
			lexer.token = Token{TtUnknown, lexeme, startPos}
			return
		}
	} else {
		// Normal single unicode rune
		lexeme += string(lexer.ch)
		lexer.nextRune()
	}

	// Expect closing '
	if lexer.ch == '\'' {
		lexeme += string(lexer.ch)
		lexer.nextRune()
		lexer.token = Token{TtChar, lexeme, startPos}
	} else {
		lexer.errorHandler(startPos, "unterminated char literal")
		lexer.token = Token{TtUnknown, lexeme, startPos}
	}
}

func (lexer *Lexer) skipWhitespaceAndComments() {
	for {
		if lexer.eoi {
			return
		}

		if lexer.ch == ' ' || lexer.ch == '\n' || lexer.ch == '\t' || lexer.ch == '\r' {
			lexer.nextRune()
			continue
		}

		if lexer.ch == '/' && lexer.peekRuneIs('/') {
			for !lexer.eoi && lexer.ch != '\n' {
				lexer.nextRune()
			}
			continue
		}

		if lexer.ch == '/' && lexer.peekRuneIs('*') {
			lexer.nextRune()
			lexer.nextRune()
			for !lexer.eoi {
				if lexer.ch == '*' && lexer.peekRuneIs('/') {
					lexer.nextRune()
					lexer.nextRune()
					break
				}
				lexer.nextRune()
			}
			continue
		}

		return
	}
}

/*
Consumes runes to check if they are a keyword.

Returns true if a keyword is found, false if not. Also returns the string found.
This string is used to check later on if the string is an identifier
*/
func (lexer *Lexer) readKeywordIdentifier() bool {
	startPos := lexer.pos
	lexeme := ""
	isKeywordIdentifier := true

	for !lexer.eoi {
		if isDelimiter(lexer.ch) {
			break
		}

		if !unicode.IsLetter(lexer.ch) && !unicode.IsDigit(lexer.ch) && lexer.ch != '_' {
			isKeywordIdentifier = false
		}

		lexeme += string(lexer.ch)
		lexer.nextRune()
	}

	if b, t := lexer.isKeyword(lexeme); b && isKeywordIdentifier {
		lexer.token = Token{t, lexeme, startPos}
	} else if lexer.isIdentifier(lexeme) {
		lexer.token = Token{TtIdentifier, lexeme, startPos}
	}
	return isKeywordIdentifier
}

/*
Detect if an string is or not a keyword.

Returns a bool variable  if it is a keyword and the token for the keyword if true.
NOTE: In a future refactor this should just be replaced by the lookup function.
This funtion is not currently adding any functionality
*/
func (lexer *Lexer) isKeyword(s string) (bool, TokenType) {
	token := Lookup(s)
	if token != TtIdentifier {
		return true, token
	} else {
		return false, token
	}

}

/*
Returns true if the given string complies with all identifier rules.

- Must start with a letter or underscore
- Can have letters, underscores, digits
*/
func (lexer *Lexer) isIdentifier(w string) bool {
	// Iteration over index and character
	for i, c := range w {
		// If it is not one of the permitted chars just exit
		if !unicode.IsDigit(c) && !unicode.IsLetter(c) && c != '_' {
			return false
		}
		// If the first char is a digit just exit
		if i == 0 && unicode.IsDigit(c) {
			return false
		}
	}

	return true
}

/*
This function returns true if the token to evaluate is a threeRuneToken. Else returns false.
If returning true, then two runes are passed so that then when setting the token the third one is also passed.
*/
func (lexer *Lexer) threeRuneToken() bool {
	char := lexer.ch
	lexeme := string(lexer.ch)
	startPos := lexer.pos

	if next, err := lexer.peekRune(); !err && char == '<' && next == '<' {
		lexer.nextRune()
		lexeme += string(next)
		if next, err := lexer.peekRune(); !err && next == '=' {
			lexeme += string(next)
			lexer.token = Token{TtOpBitShlAssign, lexeme, startPos}
			lexer.nextRune()
			lexer.nextRune()
			return true
		} else {
			lexer.token = Token{TtOpBitShl, lexeme, startPos}
			lexer.nextRune()
			return true
		}

	} else if next, err := lexer.peekRune(); !err && char == '>' && next == '>' {
		lexer.nextRune()
		lexeme += string(next)
		if next, err := lexer.peekRune(); !err && next == '=' {
			lexeme += string(next)
			lexer.token = Token{TtOpBitShrAssign, lexeme, startPos}
			lexer.nextRune()
			lexer.nextRune()
			return true
		} else {
			lexer.token = Token{TtOpBitShr, lexeme, startPos}
			lexer.nextRune()
			return true
		}

	} else if next, err := lexer.peekRune(); !err && char == '&' && next == '^' {
		lexer.nextRune()
		lexeme += string(next)
		if next, err := lexer.peekRune(); !err && next == '=' {
			lexeme += string(next)
			lexer.token = Token{TtOpBitAndNotAssign, lexeme, startPos}
			lexer.nextRune()
			lexer.nextRune()
			return true
		} else {
			lexer.token = Token{TtOpBitAndNot, lexeme, startPos}
			lexer.nextRune()
			return true
		}
	} else if next, err := lexer.peekRune(); !err && char == '.' && next == '.' {
		lexer.nextRune()
		lexeme += string(next)
		lexer.pos = startPos
		if next, err := lexer.peekRune(); !err && next == '.' {
			lexeme += string(next)
			lexer.token = Token{TtOpEllipsis, lexeme, startPos}
			lexer.nextRune()
			lexer.nextRune()
			return true
		} else {
			// There are no two rune tokens, just set it again to look for another point
			//lexer.pos = startPos
			// Option two is to set two tokens as points
			lexer.token = Token{TtPeriod, TtPeriod.String(), startPos}
			lexer.setToken(TtPeriod)
			return false
		}
	} else {

		return false
	}
}

// NextToken reads and returns the next token and an error indicator (non-nil indicates an error).
// Non-terminating strings, runes (chars) and comments should return an error.
// An TtUnknown token is returned if an unknown input is encountered.
func (lexer *Lexer) NextToken() Token {
	// Start each iteration by skipping any whitespace and comments
	lexer.skipWhitespaceAndComments()

	// If at the end of file, just return with that token
	if lexer.eoi {
		lexer.setToken(TtEOI)
		return lexer.token
	}

	// Start lexing
	switch lexer.ch {
	case ',':
		lexer.setToken(TtComma)
	case ';':
		lexer.setToken(TtSemicolon)
	case '(':
		lexer.setToken(TtLParen)
	case ')':
		lexer.setToken(TtRParen)
	case '+':
		lexer.setToken(TtOpAdd, pair{'=', TtOpAddAssign}, pair{'+', TtOpInc})
	case '-':
		lexer.setToken(TtOpSub, pair{'=', TtOpSubAssign}, pair{'-', TtOpDec})
	case '*':
		lexer.setToken(TtOpMul, pair{'=', TtOpMulAssign})
	case '/':
		lexer.setToken(TtOpDiv, pair{'=', TtOpDivAssign})
	case '%':
		lexer.setToken(TtOpMod, pair{'=', TtOpModAssign})
	case '&':
		if !lexer.threeRuneToken() {
			lexer.setToken(TtOpBitAnd, pair{'=', TtOpBitAndAssign}, pair{'&', TtOpAnd})
		}
	case '|':
		lexer.setToken(TtOpBitOr, pair{'=', TtOpBitOrAssign}, pair{'|', TtOpOr})
	case '=':
		lexer.setToken(TtOpAssign, pair{'=', TtOpEq})
	case '^':
		lexer.setToken(TtOpBitXor, pair{'=', TtOpBitXorAssign})
	case '<':
		if !lexer.threeRuneToken() {
			lexer.setToken(TtOpLt, pair{'-', TtOpArrow}, pair{'=', TtOpLe})
		}
	case '>':
		if !lexer.threeRuneToken() {
			lexer.setToken(TtOpGt, pair{'=', TtOpGe})
		}
	case '!':
		lexer.setToken(TtOpNot, pair{'=', TtOpNe})
	case ':':
		lexer.setToken(TtColon, pair{'=', TtOpDefine})
	case '[':
		lexer.setToken(TtLBracket)
	case ']':
		lexer.setToken(TtRBracket)
	case '{':
		lexer.setToken(TtLBrace)
	case '}':
		lexer.setToken(TtRBrace)
	case '.':
		if r, _:= lexer.peekRune(); isNumberical(r) {
			lexer.readNumber()
		}else if !lexer.threeRuneToken() {
			lexer.setToken(TtPeriod)
		}
	case '~':
		lexer.setToken(TtTilde)
	default:
		// Check for integers, float, char, string, identifiers and unknown
		if lexer.ch >= '0' && lexer.ch <= '9' {
			//NOTE: Will add the imaginary numbers inside this funciton
			lexer.readNumber()
		} else if lexer.ch == '\'' {
			lexer.readChar()
		} else if lexer.ch == '"' {
			lexer.readString()
		} else {
			if !lexer.readKeywordIdentifier() {
				lexer.setToken(TtUnknown)
			}

		}
	}
	return lexer.token
}

func isNumberical(c rune)  bool { return (c >= '0' &&  c <= '9') }
