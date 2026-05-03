package ast

type NodeKind string

const (
	KindDocument NodeKind = "Document"
	KindObject   NodeKind = "Object"
	KindArray    NodeKind = "Array"
	KindPair     NodeKind = "Pair"
	KindString   NodeKind = "String"
	KindNumber   NodeKind = "Number"
	KindBool     NodeKind = "Bool"
	KindNull     NodeKind = "Null"
)

type Node interface {
	Kind() NodeKind
}

type Document struct {
	Root Node
}

func (d *Document) Kind() NodeKind { return KindDocument }

type Object struct {
	Pairs []*Pair
}

func (o *Object) Kind() NodeKind { return KindObject }

type Pair struct {
	Key   string
	Value Node
}

func (p *Pair) Kind() NodeKind { return KindPair }

type Array struct {
	Items []Node
}

func (a *Array) Kind() NodeKind { return KindArray }

type String struct {
	Value string
}

func (s *String) Kind() NodeKind { return KindString }

type Number struct {
	Value string
}

func (n *Number) Kind() NodeKind { return KindNumber }

type Bool struct {
	Value bool
}

func (b *Bool) Kind() NodeKind { return KindBool }

type Null struct{}

func (n *Null) Kind() NodeKind { return KindNull }
