/*
Command lexer contains the lexical analyzer for the grobbit language. It is defined as a command inside the grobbit module so that it can be called with a .gr file. Usually no errors should display for the lexer unless there is some unexpected rune in the file. Then a new .lex file is generated and the command outouts 0 if everything goes as planned and !0 if errors.
*/
package main

import (
	"fmt"
	"os"
)

func outputString(outputPos bool, line, col int, tokenName, lexeme string) string {
	if lexeme == "" { // Go scanner does not return lexemes unless needed (e.g., identifiers and literals)
		lexeme = tokenName
	}
	pos := ""
	if outputPos {
		pos = fmt.Sprintf("(%d %d)", line, col)
	}
	return fmt.Sprintf("%s '%s' '%s'", pos, tokenName, lexeme)
}

func runLexer(filename string) {
	fmt.Println("TestGrobbitLexer")
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
		return
	}
	defer file.Close() // Ensure the file is closed when the function exits

	var lines []string
	errorHandler := func(pos Position, msg string) {
		var txt string
		txt = fmt.Sprintf("Error: (%d %d): %s\n", pos.Line, pos.Col, msg)
		lines = append(lines, txt)
	}

	var lexer Lexer
	// reader := bufio.NewReader(file)
	lexer.Init(file, errorHandler)
	for tok := lexer.NextToken(); tok.Type != TtEOI; tok = lexer.NextToken() {
		txt := outputString(true, tok.Pos.Line, tok.Pos.Col, tok.Type.String(), tok.Lexeme)
		lines = append(lines, txt+"\n")
	}
	for _, line := range lines {
		fmt.Print(line)
	}
}

func main() {
	runLexer(os.Args[1])
}
