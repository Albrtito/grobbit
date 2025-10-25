package grobbit

import (
	"strings"
)

type VarKind uint8

const (
	_          VarKind = iota // (not meaningful)
	PackageVar                // a package-level variable
	LocalVar                  // a local variable
	ParamVar                  // a function parameter variable
)

type Object interface {
	Parent() *Scope
	Name() string
	Pos() Position
	Type() Type
	String() string
	setType(Type)
	setParent(*Scope)
}

// An object implements the common parts of an Object.
type object struct {
	parent *Scope
	name   string
	pos    Position
	typ    Type
}

func (obj *object) Parent() *Scope { return obj.parent }
func (obj *object) Name() string   { return obj.name }
func (obj *object) Pos() Position  { return obj.pos }
func (obj *object) Type() Type     { return obj.typ }

// func (obj *object) Id() string              { return Id(obj.pkg, obj.name) }
func (obj *object) String() string          { panic("abstract") }
func (obj *object) setParent(parent *Scope) { obj.parent = parent }
func (obj *object) setType(typ Type)        { obj.typ = typ }

type PkgName struct {
	object
	path string
}

func (p *PkgName) Path() string { return p.path }
func (p *PkgName) String() string {
	var str string
	if p.name != p.path {
		str = p.Name() + " (" + p.Path() + ")"
	} else {
		str = p.Name()
	}
	return "package " + str
}

func NewPkgName(parent *Scope, impNode *ImportSpecNode, typ Type) *PkgName {
	var name string
	if impNode.Tok.Type == TtIdentifier {
		name = impNode.Tok.Lexeme
	} else {
		name = strings.Trim(impNode.Path, "\"")
	}
	// NOTE: .  imports all methods (cannot do here) Disallow in Grobbit?
	return &PkgName{object{parent, name, impNode.Tok.Pos, typ}, impNode.Path}
}

type Const struct {
	object
}

func (v *Const) String() string { return "const " + v.Name() + " " + v.typ.String() }

func NewConst(parent *Scope, idNode *IdentifierNode, typ Type) *Const {
	return &Const{object{parent, idNode.Tok.Lexeme, idNode.Tok.Pos, typ}}
}

type Var struct {
	object
	kind VarKind
}

func (v *Var) String() string {
	typeStr := "nil"
	if !IsNil(v.typ) {
		typeStr = v.typ.String()
	}
	return /*v.kind.String()*/ "var" + " " + v.Name() + " " + typeStr // + " : " + v.Pos().String()
}

func NewVar(parent *Scope, kind VarKind, idNode *IdentifierNode, typ Type) *Var {
	return &Var{object: object{parent, idNode.Tok.Lexeme, idNode.Tok.Pos, typ}, kind: kind}
}

type Func struct {
	object
}

func (f *Func) String() string { return "func " + f.Name() + f.typ.String() }

func NewFunc(parent *Scope, typ *SignatureType, funcNode *FuncDeclNode) *Func {
	return &Func{object{parent, funcNode.Name.Tok.Lexeme, funcNode.Name.Tok.Pos, typ}}
}

type TypeName struct {
	object
}

func NewTypeName(parent *Scope, idNode *IdentifierNode, typ Type) *Const {
	return &Const{object{parent, idNode.Tok.Lexeme, idNode.Tok.Pos, typ}}
}

func (t *TypeName) String() string { return "type " + t.Name() + t.typ.String() }
