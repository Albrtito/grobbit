package grobbit

//////////////////////////////////////////////////////////////////////////////////////

type Node interface {
}

// ExprNode implement the Expr interface.
type ExprNode interface {
	Node
	exprNode()
	GetType() Type
	SetType(Type)
	//GetToken() Token  // Note, would be better if in Node
}

// StmtNode implement the Stmt interface.
type StmtNode interface {
	Node
	stmtNode()
}

// SpecNode implement the Spec interface.
type SpecNode interface {
	Node
	specNode()
}

// DeclNode implement the Decl interface.
type DeclNode interface {
	Node
	declNode()
}

//////////////////////////////////////////////////////////////////////////////////////

type exprNode_ struct {
	typ Type
}

func (node *exprNode_) exprNode()        {}
func (node *exprNode_) GetType() Type    { return node.typ }
func (node *exprNode_) SetType(typ Type) { node.typ = typ }

type (
	IdentifierNode struct {
		exprNode_
		Tok Token
	}

	LiteralNode struct {
		exprNode_
		Tok Token
	}

	SelectorExprNode struct {
		exprNode_
		Tok  Token
		Expr ExprNode        // expression
		Sel  *IdentifierNode // field selector
	}

	CallExprNode struct {
		exprNode_
		Tok  Token
		Fun  ExprNode   // function expression
		Args []ExprNode // function arguments; or nil
	}

	StarExprNode struct { // Used for *x (instead of UnaryExprNode to be more like Go implementation)
		exprNode_
		Tok  Token
		Expr ExprNode // operand
	}

	UnaryExprNode struct {
		exprNode_
		Tok  Token
		Expr ExprNode // operand
	}

	BinaryExprNode struct {
		exprNode_
		Tok Token
		Lhs ExprNode // left operand
		Rhs ExprNode // right operand
	}
)

func NewIdentifier(tt TokenType, name string) *IdentifierNode {
	//return &IdentifierNode{exprNode_{}, Token{tt, name, Position{0, 0}}}
	token := Token{tt, name, Position{0, 0}}
	return &IdentifierNode{Tok: token}
}

/*
// func (*BadExpr) exprNode()        {}
func (*IdentifierNode) exprNode() {}
// func (*Ellipsis) exprNode()       {}
func (*LiteralNode) exprNode() {}
// func (*FuncLit) exprNode()        {}
// func (*CompositeLit) exprNode()   {}
// func (*ParenExpr) exprNode()    {}
func (*SelectorExprNode) exprNode() {}
// func (*IndexExpr) exprNode()      {}
// func (*IndexListExpr) exprNode()  {}
// func (*SliceExpr) exprNode()      {}
// func (*TypeAssertExpr) exprNode() {}
func (*CallExprNode) exprNode() {}
func (*StarExprNode) exprNode()   {}
func (*UnaryExprNode) exprNode()  {}
func (*BinaryExprNode) exprNode() {}
//func (*KeyValueExpr) exprNode()   {}
//func (*ArrayType) exprNode()     {}
//func (*StructType) exprNode()    {}
//func (*FuncType) exprNode()      {}
//func (*InterfaceType) exprNode() {}
//func (*MapType) exprNode()       {}
//func (*ChanType) exprNode()      {}
*/

//////////////////////////////////////////////////////////////////////////////////////

type (

	// DeclStmtNode represents a declaration in a statement list.
	DeclStmtNode struct {
		Tok  Token
		Decl DeclNode // *GenDecl for 'const' and 'var'
	}

	EmptyStmtNode struct { // NOTE: Needed?
		Tok Token
	}

	ExprStmtNode struct {
		Tok  Token
		Expr ExprNode
	}

	IncDecStmtNode struct {
		Tok  Token
		Expr ExprNode
	}

	AssignStmtNode struct {
		Tok Token
		Lhs []ExprNode
		Rhs []ExprNode
	}

	ReturnStmtNode struct {
		Token   Token // NOTE: rename to Tok
		Results []ExprNode
	}

	BranchStmtNode struct {
		Tok Token // either 'break' or 'continue' statement
	}

	BlockStmtNode struct {
		Tok  Token
		List []StmtNode
	}

	IfStmtNode struct {
		Tok  Token
		Init StmtNode // initialization statement or nil
		Cond ExprNode // condition
		Body *BlockStmtNode
		Else StmtNode // else block, if-statement or nil
	}

	ForStmtNode struct {
		Tok  Token
		Init StmtNode // initialization statement; or nil
		Cond ExprNode // condition; or nil
		Post StmtNode // post iteration statement; or nil
		Body *BlockStmtNode
	}
)

// func (*BadStmt) stmtNode()        {}
func (*DeclStmtNode) stmtNode()  {}
func (*EmptyStmtNode) stmtNode() {}

// func (*LabeledStmt) stmtNode()    {}
func (*ExprStmtNode) stmtNode() {}

// func (*SendStmt) stmtNode()       {}
func (*IncDecStmtNode) stmtNode() {}
func (*AssignStmtNode) stmtNode() {}

// func (*GoStmt) stmtNode()         {}
// func (*DeferStmt) stmtNode()      {}
func (*ReturnStmtNode) stmtNode() {}
func (*BranchStmtNode) stmtNode() {}
func (*BlockStmtNode) stmtNode()  {}
func (*IfStmtNode) stmtNode()     {}

// func (*CaseClause) stmtNode()     {}
// func (*SwitchStmt) stmtNode()     {}
// func (*TypeSwitchStmt) stmtNode() {}
// func (*CommClause) stmtNode()     {}
// func (*SelectStmt) stmtNode()     {}
func (*ForStmtNode) stmtNode() {}

//func (*RangeStmt) stmtNode()      {}

//////////////////////////////////////////////////////////////////////////////////////

type (
	Field struct {
		Names []*IdentifierNode
		Type  ExprNode
	}

	FuncType struct {
		Params  []*Field // (incoming) parameters; non-nil
		Returns []*Field // (outgoing) results; or nil
	}

	ImportSpecNode struct { // Used for ImportSpec
		Tok  Token           // first token in spec: TtString, TtPeriod, or TtIdentifier
		Name *IdentifierNode // identifier or nil
		Path string          // import path
	}

	ValueSpecNode struct { // Used for ConstSpec and VarSpec
		Token  Token             // NOTE: rename Tok
		Names  []*IdentifierNode // value names (len(Names) > 0)
		Type   ExprNode          // value type; or nil
		Values []ExprNode        // initial values; or nil
	}
)

func (*ImportSpecNode) specNode() {}
func (*ValueSpecNode) specNode()  {}

type (
	GenDeclNode struct {
		Tok   Token // TtKwImport, TtKwConst, TtKwVar
		Specs []SpecNode
	}

	FuncDeclNode struct {
		Tok  Token           // TtKwFunc
		Name *IdentifierNode // function/method name
		Type *FuncType       // function signature: type and value parameters, results, and position of "func" keyword
		Body *BlockStmtNode  // function body; or nil for external (non-Go) function
	}
)

func (*GenDeclNode) declNode()  {}
func (*FuncDeclNode) declNode() {}

type FileNode struct {
	Tok     Token
	Name    *IdentifierNode   // package name
	Imports []*ImportSpecNode // imports in this file
	Decls   []DeclNode        // top-Level declarations; or nil
}
