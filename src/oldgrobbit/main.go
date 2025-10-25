// For next time, make Go AST?
package main

import (
	"ProjectGrobbit/grobbit"
	"bufio"
	"fmt"
	"go/ast"
	"go/importer"
	gp "go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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

func MyErrorHandler(pos token.Position, msg string) {
	fmt.Printf("Error: (%d %d): %s\n", pos.Line, pos.Column, msg)
}

func testGrobbitLexer(filename string) {
	fmt.Println("TestGrobbitLexer")
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
		return
	}
	defer file.Close() // Ensure the file is closed when the function exits

	var lines []string
	var errorHandler = func(pos grobbit.Position, msg string) {
		var txt string
		txt = fmt.Sprintf("Error: (%d %d): %s\n", pos.Line, pos.Col, msg)
		lines = append(lines, txt)
	}

	var lexer grobbit.Lexer
	reader := bufio.NewReader(file)
	lexer.Init(reader, errorHandler)
	for tok := lexer.NextToken(); tok.Type != grobbit.TtEOI; tok = lexer.NextToken() {
		txt := outputString(true, tok.Pos.Line, tok.Pos.Col, tok.Type.String(), tok.Lexeme)
		lines = append(lines, txt+"\n")
	}
	for _, line := range lines {
		fmt.Print(line)
	}
}

func testGoLexer(filename string) {
	fmt.Println("TestGoLexer")
	b, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	var fs = token.NewFileSet()
	f := fs.AddFile(filename, fs.Base(), len(b))
	var s scanner.Scanner
	s.Init(f, b, MyErrorHandler, 2) // Undocumented/exported debug mode -- suppress automatic ; insertions.
	for {
		pos, tok, lit := s.Scan() // Get position, token type, and literal value
		if tok == token.EOF {
			break // End of file
		}
		fmt.Println(outputString(true, fs.Position(pos).Line, fs.Position(pos).Column, tok.String(), lit))
	}
}

func testGrobbitParser(filename string, printAST bool) grobbit.Node {
	fmt.Println("TestGrobbitParser")
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
		return nil
	}
	defer file.Close() // Ensure the file is closed when the function exits

	var lines []string
	var errorHandler = func(pos grobbit.Position, msg string) {
		var txt string
		txt = fmt.Sprintf("Error: (%d %d): %s\n", pos.Line, pos.Col, msg)
		lines = append(lines, txt)
	}

	var lexer grobbit.Lexer
	reader := bufio.NewReader(file)
	lexer.Init(reader, errorHandler)
	var parser grobbit.Parser
	parser.Init(&lexer)
	astree := parser.Parse()

	if printAST && astree != nil {
		//ast.Print(nil, astree)
		var pv grobbit.PrintVisitor
		outputString := pv.Root(astree)
		fmt.Println(outputString)
	}
	return astree
}

func testGoParser(filename string, printAST bool) {
	fmt.Println("TestGoParser")
	b, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	var fs = token.NewFileSet()
	f := fs.AddFile(filename, fs.Base(), len(b))
	fmt.Println(f)

	astNode, err := gp.ParseFile(fs, filename, nil, 0)
	if err != nil {
		if list, ok := err.(scanner.ErrorList); ok {
			for _, e := range list {
				fmt.Printf("Parsing error: %s\n", e.Error())
			}
		} else {
			log.Fatalf("Unexpected error type: %v", err)
		}
	}
	if printAST {
		fmt.Println("------------------")
		ast.Print(fs, astNode)
	}
}

func testGrobbitSemana(astree grobbit.Node, printScopes bool) (grobbit.Node, *grobbit.Scope, int) {
	var lines []string
	var errorHandler = func(pos grobbit.Position, msg string) {
		var txt string
		txt = fmt.Sprintf("Error: (%d %d): %s\n", pos.Line, pos.Col, msg)
		lines = append(lines, txt)
	}

	fmt.Println("TestGrobbitSemana")
	var scopes *grobbit.Scope
	if astree != nil {
		var sav grobbit.SAVisitor
		scopes = sav.Root(astree, errorHandler)
		if printScopes {
			re := regexp.MustCompile(` 0x[0-9a-fA-F]+`)
			outputString := re.ReplaceAllString(scopes.String(), "")
			fmt.Println(outputString)
		}
		for _, line := range lines {
			fmt.Print(line)
		}
	}
	return astree, scopes, len(lines)
}

func testGoSemana(filename string) {
	fmt.Println("TestGoSemana")
	b, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	var fs = token.NewFileSet()
	f := fs.AddFile(filename, fs.Base(), len(b))
	fmt.Println(f)

	astNode, err := gp.ParseFile(fs, filename, nil, 0)
	if err != nil {
		if list, ok := err.(scanner.ErrorList); ok {
			for _, e := range list {
				fmt.Printf("Parsing error: %s\n", e.Error())
			}
		} else {
			log.Fatalf("Unexpected error type: %v", err)
		}
	}

	// Configure the type checker
	conf := types.Config{
		Importer: importer.Default(),
		Error: func(err error) {
			// Handle type errors, e.g., print them
			fmt.Printf("Type error: %v\n", err)
		},
	}

	// Create a types.Info struct to collect type information
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}

	// Type-check the package
	pkg, err := conf.Check("main", fs, []*ast.File{astNode}, info)
	if err != nil {
		// Note: conf.Error handler will already print type errors,
		// but conf.Check itself returns an error if there are any.
		log.Printf("Package check failed: %v", err)
	} else {
		fmt.Printf("Package %q type-checked successfully.\n", pkg.Path())
	}
	/*/
	// You can now access type information through the 'info' struct
	// For example, to find the type of 'x':
	for id, obj := range info.Defs {
		if obj != nil {
			fmt.Printf("Variable '%s' has type: %s\n", id.Name, obj.Type().String())
		}
	}
	for _, s := range info.Scopes {
		str := s.String()
		if strings.HasPrefix(str, "function ") || strings.HasPrefix(str, "block ") ||
			strings.HasPrefix(str, "if ") || strings.HasPrefix(str, "for ") {
			continue
		}
	*/
	var buf strings.Builder
	pkg.Scope().WriteTo(&buf, 0, true)
	re := regexp.MustCompile(` 0x[0-9a-fA-F]+`)
	outputString := re.ReplaceAllString(buf.String(), "")
	fmt.Println(outputString)

}

func replaceFileSuffix(filename, newSuffix string) string {
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	nameWithoutExt := strings.TrimSuffix(base, ext)
	newFilename := nameWithoutExt + newSuffix
	dir := filepath.Dir(filename)
	if dir == "." { // No directory path, just the filename
		return newFilename
	}
	return filepath.Join(dir, newFilename)
}

func testGrobbitICG(filenameOut string, astree grobbit.Node, scopes *grobbit.Scope) {
	var lines []string
	var errorHandler = func(pos grobbit.Position, msg string) {
		var txt string
		txt = fmt.Sprintf("Error: (%d %d): %s\n", pos.Line, pos.Col, msg)
		lines = append(lines, txt)
	}

	fmt.Println("TestGrobbitICG")
	if astree != nil {
		var sir grobbit.IRVisitor
		sir.Root(filenameOut, astree, errorHandler, scopes)
		for _, line := range lines {
			fmt.Print(line)
		}
	}
}

func main() {
	var (
		runGrobbit, runGo, runLexer, runParser, runSemana, runIcg = false, false, false, false, false, false
		filename                                                  = "test/coverage.gr"
	)

	// Check command-line arguments
	programName := os.Args[0]
	fmt.Println("Running program:", programName)
	fmt.Println("Arguments to the program:")
	for _, arg := range os.Args[1:] {
		fmt.Print(" ", arg)
	}
	fmt.Println()
	for _, arg := range os.Args[1:] {
		if arg == "grobbit" {
			runGrobbit = true
		} else if arg == "go" {
			runGo = true
		} else if arg == "lexer" {
			runLexer = true
		} else if arg == "parser" {
			runParser = true
		} else if arg == "semana" {
			runSemana = true
		} else if arg == "icg" {
			runIcg = true
		} else if strings.HasSuffix(arg, ".gr") {
			filename = arg
		}
	}

	// If neither is set, run Grobbit test by default
	if !(runGrobbit || runGo) {
		runGrobbit = true
	}
	// If none is set, run lexer test by default
	if !(runLexer || runParser || runSemana || runIcg) {
		runLexer = true
	}

	if runLexer {
		// Grobbit and Go lexers should have (almost) identical output.
		if runGrobbit {
			fmt.Println("\n============================================")
			testGrobbitLexer(filename)
		}
		if runGo {
			fmt.Println("\n============================================")
			testGoLexer(filename)
		}
	}
	if runParser {
		// Grobbit and Go use slightly different ASTs, so there are some differences between the outputs;
		// however, it will give you an idea of the AST to generate.
		if runGrobbit {
			fmt.Println("\n============================================")
			testGrobbitParser(filename, true)
		}
		if runGo {
			fmt.Println("\n============================================")
			testGoParser(filename, true)
		}
	}
	if runSemana {
		if runGrobbit {
			fmt.Println("\n============================================")
			testGrobbitSemana(testGrobbitParser(filename, false), true)
		}
		if runGo {
			fmt.Println("\n============================================")
			testGoSemana(filename)
		}
	}
	if runIcg {
		if runGrobbit {
			fmt.Println("\n============================================")
			astree, scopes, noErr := testGrobbitSemana(testGrobbitParser(filename, false), false)
			if noErr == 0 {
				filenameOut := replaceFileSuffix(filename, ".ll")
				testGrobbitICG(filenameOut, astree, scopes)
			} else {
				fmt.Println("Skipping code generation because of errors reported by the semantic analysis!")
			}
		}
		if runGo {
			fmt.Println("\n============================================")
			fmt.Println("\n No Go test ICG!")
		}
	}

}
