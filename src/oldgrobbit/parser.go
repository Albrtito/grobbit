package grobbit

import (
	"fmt"
)

type Parser struct {
	lexer *Lexer
	token Token
}

///////////////////////////////////// Helper methods ///////////////////////////////////////

func (parser *Parser) oneOf(ttcheck TokenType, tts ...TokenType) bool {
	for _, Tt := range tts {
		if ttcheck == Tt {
			return true
		}
	}
	return false
}

func (parser *Parser) matchError(msg string) {
	fmt.Println("Parsing error:", msg)
	panic("Parser.match: invalid token")
}

func (parser *Parser) match(tt TokenType) {
	if parser.token.Type != tt {
		msg := fmt.Sprintf("found '%s' but expected '%s' at position %s.", parser.token.Type, tt, parser.token.Pos)
		parser.matchError(msg)
	}
	parser.token = parser.lexer.NextToken()
}

func (parser *Parser) matchIf(tt TokenType) bool {
	if parser.token.Type == tt {
		parser.match(tt)
		return true
	}
	return false
}

///////////////////////////////////// Exported methods ///////////////////////////////////////

func (parser *Parser) Init(lex *Lexer) {
	parser.lexer = lex
	parser.token = parser.lexer.NextToken()
}

func (parser *Parser) Parse() *FileNode {
	var (
		imports []*ImportSpecNode
		decls   []DeclNode
	)
	token := parser.token
	parser.match(TtKwPackage)
	ident := parser.Identifier()
	parser.matchIf(TtSemicolon)
	for parser.token.Type == TtKwImport {
		specs := parser.ImportDecl()
		imports = append(imports, specs...)
		parser.matchIf(TtSemicolon)
	}
	for parser.oneOf(parser.token.Type, TtKwConst, TtKwVar, TtKwFunc) {
		var decl DeclNode
		switch parser.token.Type {
		case TtKwConst:
			decl = parser.ConstDecl()
		case TtKwVar:
			decl = parser.VarDecl()
		case TtKwFunc:
			decl = parser.FuncDecl()
		default:
			// do nothing (should not happen)
		}
		decls = append(decls, decl)
		parser.matchIf(TtSemicolon)
	}
	parser.match(TtEOI)
	return &FileNode{token, ident, imports, decls}
}

func (parser *Parser) ImportDecl() []*ImportSpecNode {
	var (
		spec  *ImportSpecNode
		specs []*ImportSpecNode
	)
	parser.match(TtKwImport)
	if parser.matchIf(TtLParen) {
		for parser.oneOf(parser.token.Type, TtPeriod, TtIdentifier, TtString) {
			spec = parser.ImportSpec()
			specs = append(specs, spec)
			parser.matchIf(TtSemicolon)
		}
		parser.match(TtRParen)
	} else {
		spec = parser.ImportSpec()
		specs = append(specs, spec)
	}
	return specs
}

func (parser *Parser) ImportSpec() *ImportSpecNode {
	var identifier *IdentifierNode = nil
	token := parser.token
	if parser.matchIf(TtPeriod) {
		// nothing
	} else if parser.matchIf(TtIdentifier) {
		// nothing
	}
	path := parser.token.Lexeme
	parser.match(TtString)
	// Token is TtString, TtComma, or TtIdentifier depending on whether path is prefixed or not.
	return &ImportSpecNode{token, identifier, path}
}

func (parser *Parser) VarDecl() DeclNode {
	var (
		spec  SpecNode
		specs []SpecNode
	)
	token := parser.token
	parser.match(TtKwVar)
	if parser.matchIf(TtLParen) {
		for parser.token.Type == TtIdentifier {
			spec = parser.VarSpec()
			specs = append(specs, spec)
			parser.matchIf(TtSemicolon)
		}
		parser.match(TtRParen)
	} else {
		spec = parser.VarSpec()
		specs = append(specs, spec)

	}
	return &GenDeclNode{token, specs}
}

func (parser *Parser) VarSpec() *ValueSpecNode {
	var (
		typeExpr ExprNode   = nil
		exprs    []ExprNode = nil
	)
	token := parser.token
	idents := parser.Identifiers()
	if parser.token.Type == TtIdentifier {
		typeExpr = parser.Type()
	}
	if parser.matchIf(TtOpAssign) {
		exprs = parser.Expressions()
	}
	return &ValueSpecNode{token, idents, typeExpr, exprs}
}

func (parser *Parser) FuncDecl() DeclNode {
	var (
		returns []*Field
	)
	// Important: only supports named parameters for function parameters and unnamed for function return values.
	token := parser.token
	parser.match(TtKwFunc)
	ident := parser.Identifier()
	params := parser.Parameters(true)
	if parser.token.Type != TtLBrace {
		if parser.token.Type == TtLParen {
			returns = parser.Parameters(false)
		} else {
			field := parser.ParamDecl(false)
			returns = append(returns, field)
		}
	}
	body := parser.BlockStatement()
	return &FuncDeclNode{token, ident, &FuncType{params, returns}, body}
}

func (parser *Parser) Type() ExprNode {
	var expr ExprNode
	if parser.token.Type == TtLParen {
		parser.match(TtLParen)
		expr = parser.Type()
		parser.match(TtRParen)
	} else if parser.token.Type == TtOpMul {
		expr = parser.PointerType()
	} else {
		expr = parser.TypeName()
	}
	return expr
}

func (parser *Parser) TypeName() ExprNode {
	var expr ExprNode
	expr = parser.Identifier()
	token := parser.token
	if parser.matchIf(TtPeriod) {
		ident := parser.Identifier()
		expr = &SelectorExprNode{token, expr, ident}
	}
	return expr
}

func (parser *Parser) PointerType() *StarExprNode {
	token := parser.token
	parser.match(TtOpMul)
	expr := parser.Type()
	return &StarExprNode{token, expr}
}

func (parser *Parser) Identifiers() []*IdentifierNode {
	var idents []*IdentifierNode
	ident := parser.Identifier()
	idents = append(idents, ident)
	for parser.matchIf(TtComma) {
		ident := parser.Identifier()
		idents = append(idents, ident)
	}
	return idents
}

func (parser *Parser) Parameters(named bool) []*Field {
	var fields []*Field
	parser.match(TtLParen)
	for parser.token.Type != TtRParen {
		field := parser.ParamDecl(named)
		fields = append(fields, field)
		if parser.token.Type != TtRParen {
			parser.match(TtComma)
		}
	}
	parser.match(TtRParen)
	return fields
}

func (parser *Parser) ParamDecl(named bool) *Field {
	var idents []*IdentifierNode
	if named {
		idents = parser.Identifiers()
	}
	expr := parser.Type()
	return &Field{idents, expr}
}

//////////////////////////////////////////////////////////////////////////////////////////////////////

func (parser *Parser) Statement() StmtNode {
	var stmt StmtNode = nil
	switch parser.token.Type {
	case TtKwConst, TtKwVar:
		stmt = parser.DeclStatement()
	case TtKwReturn:
		stmt = parser.ReturnStatement()
	case TtKwContinue:
		stmt = parser.ContinueStatement()
	case TtKwBreak:
		stmt = parser.BreakStatement()
	case TtKwIf:
		stmt = parser.IfStatement()
	case TtKwFor:
		stmt = parser.ForStatement()
	case TtLBrace:
		stmt = parser.BlockStatement()
	default:
		stmt = parser.SimpleStatement()
	}
	return stmt
}

func (parser *Parser) DeclStatement() *DeclStmtNode {
	var decl DeclNode
	token := parser.token
	if parser.matchIf(TtKwConst) {
		decl = parser.ConstDecl()
	} else {
		decl = parser.VarDecl()
	}
	return &DeclStmtNode{token, decl}
}

func (parser *Parser) BlockStatement() *BlockStmtNode {
	var stmts []StmtNode
	token := parser.token
	parser.match(TtLBrace)
	for parser.token.Type != TtRBrace {
		stmt := parser.Statement()
		stmts = append(stmts, stmt)
		parser.matchIf(TtSemicolon)
	}
	parser.match(TtRBrace)
	return &BlockStmtNode{token, stmts}
}

func (parser *Parser) ReturnStatement() *ReturnStmtNode {
	var exprs []ExprNode
	token := parser.token
	parser.match(TtKwReturn)
	if !parser.oneOf(parser.token.Type, TtSemicolon, TtRBrace) { // Note: implicit semicolons?
		exprs = parser.Expressions()
	}
	return &ReturnStmtNode{token, exprs}
}

func (parser *Parser) ContinueStatement() StmtNode {
	token := parser.token
	parser.match(TtKwContinue)
	return &BranchStmtNode{token}
}

func (parser *Parser) ForStatement() *ForStmtNode {
	var init, cond, post StmtNode = nil, nil, nil
	token := parser.token
	parser.match(TtKwFor)
	if parser.token.Type != TtLBrace {
		init = parser.SimpleStatement()
		if parser.matchIf(TtSemicolon) { // ... for loop with a for clause
			if parser.token.Type != TtSemicolon {
				cond = parser.SimpleStatement()
			}
			parser.match(TtSemicolon)
			if parser.token.Type != TtLBrace {
				post = parser.SimpleStatement()
			}
		} else { // ... for loop with only a condition
			cond = init
			init = nil
		}
	}
	var condExpr ExprNode = nil
	if cond != nil {
		if tmp, isExpr := cond.(*ExprStmtNode); isExpr { // Ensure, condition is an ExpressionStmt
			condExpr = tmp.Expr
		} else {
			msg := fmt.Sprintf("Condition needs to be an expression at line %d.", parser.token.Pos.Line)
			parser.matchError(msg)
			// terminates
		}
	}
	block := parser.BlockStatement()
	return &ForStmtNode{token, init, condExpr, post, block}
}

func (parser *Parser) SimpleStatement() StmtNode {
	var stmt StmtNode = nil
	var exprsLhs, exprsRhs []ExprNode
	exprsLhs = parser.Expressions()
	token := parser.token
	if parser.oneOf(parser.token.Type, TtOpDefine,
		TtOpAssign, TtOpAddAssign, TtOpSubAssign, TtOpMulAssign, TtOpDivAssign, TtOpModAssign) {
		parser.match(parser.token.Type)
		exprsRhs = parser.Expressions()
		// Note: for operator TtDefine (':=')  ensure left-hand-side only identifiers or leave to semantic analysis?
		stmt = &AssignStmtNode{token, exprsLhs, exprsRhs}
	} else {
		if len(exprsLhs) != 1 {
			msg := fmt.Sprintf("Expected only a single expression at position %s.", parser.token.Pos)
			parser.matchError(msg)
			// terminates program
		} else if parser.oneOf(parser.token.Type, TtOpInc, TtOpDec) {
			parser.match(parser.token.Type)
			stmt = &IncDecStmtNode{token, exprsLhs[0]}
		} else { // Expression statement
			stmt = &ExprStmtNode{token, exprsLhs[0]}
		}
	}
	return stmt
}

//////////////////////////////////////////////////////////////////////////////////////////////////////

func (parser *Parser) Expressions() []ExprNode {
	var exprs []ExprNode
	expr := parser.Expression()
	exprs = append(exprs, expr)
	for parser.matchIf(TtComma) {
		expr = parser.Expression()
		exprs = append(exprs, expr)
	}
	return exprs
}

func (parser *Parser) Expression() ExprNode {
	var expr ExprNode = nil
	expr = parser.ExprAnd()
	for parser.matchIf(TtOpOr) { // TtOpOr has the lowest precedence (see Go specs)
		token := parser.token
		rhs := parser.ExprAnd()
		expr = &BinaryExprNode{token, expr, rhs}
	}
	return expr
}

func (parser *Parser) ExprOperand() ExprNode {
	var expr ExprNode = nil
	if parser.matchIf(TtLParen) {
		expr = parser.Expression()
		parser.match(TtRParen)
	} else if parser.oneOf(parser.token.Type, TtInt, TtFloat, TtChar, TtString) {
		expr = parser.Literal()
	} else {
		expr = parser.Identifier()
	}
	return expr
}

func (parser *Parser) Identifier() *IdentifierNode {
	node := &IdentifierNode{parser.token}
	parser.match(TtIdentifier)
	return node
}

func (parser *Parser) Literal() ExprNode {
	if !parser.oneOf(parser.token.Type, TtInt, TtFloat, TtChar, TtString) {
		msg := fmt.Sprintf("Expected a literal but found '%s' at position %s.", parser.token.Type, parser.token.Pos)
		parser.matchError(msg)
	}
	token := parser.token
	parser.match(parser.token.Type)
	return &LiteralNode{token}
}

////////////////// You implement the methods below (feel free to add methods as needed) ////////////////////

func (parser *Parser) ConstDecl() DeclNode {
	var (
		spec  SpecNode
		specs []SpecNode
	)
	token := parser.token
	parser.match(TtKwConst)
	if parser.matchIf(TtLParen) {
		for parser.token.Type == TtIdentifier {
			spec = parser.ConstSpec()
			specs = append(specs, spec)
			parser.matchIf(TtSemicolon)
		}
		parser.match(TtRParen)
	} else {
		spec = parser.ConstSpec()
		specs = append(specs, spec)

	}
	return &GenDeclNode{token, specs}
}

func (parser *Parser) ConstSpec() *ValueSpecNode {
	var (
		typeExpr ExprNode   = nil
		exprs    []ExprNode = nil
	)
	token := parser.token
	idents := parser.Identifiers()

	if parser.token.Type == TtIdentifier {
		typeExpr = parser.Type()
	}

	if parser.matchIf(TtOpAssign) {
		exprs = parser.Expressions()
	}

	return &ValueSpecNode{token, idents, typeExpr, exprs}
}

func (parser *Parser) BreakStatement() StmtNode {
	token := parser.token
	parser.match(TtKwBreak)
	return &BranchStmtNode{token}
}

func (parser *Parser) IfStatement() StmtNode {
	token := parser.token
	parser.match(TtKwIf)

	var init StmtNode = nil
	var cond ExprNode = nil

	// first is an initializer if followed by a semicolon, else its a condition
	first := parser.SimpleStatement()

	if parser.matchIf(TtSemicolon) {
		// Case: "if init; cond..."
		init = first
		condStmt := parser.SimpleStatement()

		// make sure condition is an expression
		if exprStmt, ok := condStmt.(*ExprStmtNode); ok {
			cond = exprStmt.Expr
		} else {
			parser.matchError("Condition in if statement must be an expression")
		}
	} else {
		// Case: "if cond..."
		if exprStmt, ok := first.(*ExprStmtNode); ok {
			cond = exprStmt.Expr
		} else {
			parser.matchError("Condition in if statement must be an expression")
		}
	}

	// parse the "then" block
	thenBlock := parser.BlockStatement()

	var elseBranch StmtNode = nil
	if parser.matchIf(TtKwElse) {
		if parser.token.Type == TtKwIf {
			// else if...
			elseBranch = parser.IfStatement()
		} else {
			// else {...}
			elseBranch = parser.BlockStatement()
		}
	}

	return &IfStmtNode{token, init, cond, thenBlock, elseBranch}
}

func (parser *Parser) ExprAnd() ExprNode {
	expr := parser.ExprCompare()
	for parser.matchIf(TtOpAnd) {
		token := parser.token
		rhs := parser.ExprCompare()
		expr = &BinaryExprNode{token, expr, rhs}
	}
	return expr
}

// Add functions as needed to parse expressions with the precedence (and associativity) of Grobbit operators correct
// (same as in Go). Note that you need to rewrite the grammar for reflecting the correct operator precedence.

// ExprPrimary parses primary expressions: operands, selectors (x.y).
func (parser *Parser) ExprPrimary() ExprNode {
	expr := parser.ExprOperand()

	for {
		switch parser.token.Type {
		case TtPeriod:
			token := parser.token
			parser.match(TtPeriod)
			ident := parser.Identifier()
			expr = &SelectorExprNode{token, expr, ident}
		case TtLParen:
			token := parser.token
			parser.match(TtLParen)
			var args []ExprNode
			if parser.token.Type != TtRParen {
				args = parser.Expressions()
			}
			parser.match(TtRParen)
			expr = &CallExprNode{token, expr, args}
		default:
			return expr
		}
	}
}

// ExprUnary parses unary expressions: +x, -x, !x, *x, &x.
func (parser *Parser) ExprUnary() ExprNode {
	if parser.oneOf(parser.token.Type, TtOpAdd, TtOpSub, TtOpNot, TtOpMul, TtOpBitAnd) {
		token := parser.token
		parser.match(parser.token.Type)
		expr := parser.ExprUnary()
		return &UnaryExprNode{token, expr}
	}

	return parser.ExprPrimary()
}

// ExprMul parses multiplicative expressions: x * y, x / y, x % y.
func (parser *Parser) ExprMul() ExprNode {
	expr := parser.ExprUnary()
	for parser.oneOf(parser.token.Type, TtOpMul, TtOpDiv, TtOpMod) {
		token := parser.token
		parser.match(parser.token.Type)
		rhs := parser.ExprUnary()
		expr = &BinaryExprNode{token, expr, rhs}
	}
	return expr
}

// ExprAdd parses additive expressions: x + y, x - y.
func (parser *Parser) ExprAdd() ExprNode {
	expr := parser.ExprMul()
	for parser.oneOf(parser.token.Type, TtOpAdd, TtOpSub) {
		token := parser.token
		parser.match(parser.token.Type)
		rhs := parser.ExprMul()
		expr = &BinaryExprNode{token, expr, rhs}
	}
	return expr
}

// ExprCompare parses comparison expressions: ==, !=, <, <=, >, >=.
func (parser *Parser) ExprCompare() ExprNode {
	expr := parser.ExprAdd()
	if parser.oneOf(parser.token.Type, TtOpEq, TtOpNe, TtOpLe, TtOpLt, TtOpGe, TtOpGt) {
		token := parser.token
		parser.match(parser.token.Type)
		rhs := parser.ExprAdd()

		if parser.oneOf(parser.token.Type, TtOpEq, TtOpNe, TtOpLe, TtOpLt, TtOpGe, TtOpGt) {
			parser.matchError("Chained comparisons are not allowed.")
		}

		expr = &BinaryExprNode{token, expr, rhs}
	}
	return expr
}
