package types

import "bytes"

// Initial/ simpler types
type BoqTi uint8

const (
	BTiUnknown BoqTi = iota
	BTiBOOL
	BTiI64
	BTiF64
	BTiSTR
)

// Composed/ complex types
type BoqTc uint8

const (
	BTcUnknown BoqTc = iota
	BTcARR
	BTcHASH
	BTcFN
	BTcEXPR
)

type BoqOptional uint8

const (
	BANone BoqOptional = iota
	BASome
)

// Transformer primitives
type BoqXpCheck uint8

const (
	BXpCIsUnknown BoqXpCheck = iota
	BXpCOkay
	BXpCOrder
	BXpCWithMismatch
)

// Check to see if we can freely transform lhs->rhs given our axioms
//
// 0 Any initial type may be freely transformed to type of the same set,
//
//	but higher "order" (number bigger: bool -> str)
//
// 1 Any fixed-width initial types may be freely converted between eachother
//
// Assumptions
//
//		Platform supports 64 bit (the future is now)
//	 Platform freely offers f64 <-> i64
func BoqXpUnrestricted(lhs, rhs BoqTi) BoqXpCheck {
	oneIsUnknown := int(lhs)+int(rhs) == 0
	descendingOrder := int(lhs) < int(rhs)
	bothFixedWidth := (int(lhs) > 0 && lhs != BTiSTR) && (int(rhs) > 0 && rhs != BTiSTR)

	if oneIsUnknown {
		return BXpCIsUnknown
	}

	if bothFixedWidth {
		return BXpCOkay // good!
	}

	// if lhs < rhs it goes against 0, and we already ruled out 1
	if descendingOrder {
		return BXpCOrder
	}

	return BXpCOkay
}

type BoqType uint8

const (
	TOptional BoqType = iota
	TNone
	TSome
	TBool
	TI64
	TF64
	TSTR
	TARR
	THASH
	TFN
	TEXPR
)

func (t BoqType) String() string {
	switch t {
	case TOptional:
		return "TOptional"
	case TNone:
		return "TNone"
	case TSome:
		return "TSome"
	case TBool:
		return "TBool"
	case TI64:
		return "TI64"
	case TF64:
		return "TF64"
	case TSTR:
		return "TSTR"
	case TARR:
		return "TARR"
	case THASH:
		return "THASH"
	case TFN:
		return "TFN"
	case TEXPR:
		return "TEXPR"
	default:
		return "Unknown"
	}
}

var TypeXTi = map[BoqType]BoqTi{
	TBool: BTiBOOL,
	TI64:  BTiI64,
	TF64:  BTiF64,
	TSTR:  BTiSTR,
}

var TypeXTc = map[BoqType]BoqTc{
	TARR:  BTcARR,
	THASH: BTcHASH,
	TFN:   BTcFN,
	TEXPR: BTcEXPR,
}

var TiXType = map[BoqTi]BoqType{
	BTiBOOL: TBool,
	BTiI64:  TI64,
	BTiF64:  TF64,
	BTiSTR:  TSTR,
}

var TcXType = map[BoqTc]BoqType{
	BTcARR:  TARR,
	BTcHASH: THASH,
	BTcFN:   TFN,
	BTcEXPR: TEXPR,
}

func TypeIsTi(t BoqType) bool {
	_, ok := TypeXTi[t]
	return ok
}

func TypeIsTc(t BoqType) bool {
	_, ok := TypeXTc[t]
	return ok
}

func TiToType(ti BoqTi) (BoqType, bool) {
	t, ok := TiXType[ti]
	return t, ok
}

func TcToType(tc BoqTc) (BoqType, bool) {
	t, ok := TcXType[tc]
	return t, ok
}

func TypeToTi(t BoqType) (BoqTi, bool) {
	ti, ok := TypeXTi[t]
	return ti, ok
}

func TypeToTc(t BoqType) (BoqTc, bool) {
	tc, ok := TypeXTc[t]
	return tc, ok
}

type Template interface {
	TypeSignature() string
}
type Transform struct {
	In  []BoqType
	Out []BoqType
}

func NewTransfom() *Transform {
	return &Transform{
		In:  make([]BoqType, 0),
		Out: make([]BoqType, 0),
	}
}
func (t *Transform) WithInputs(bt ...BoqType) *Transform {
	t.In = append(t.In, bt...)
	return t
}

func (t *Transform) WithOutputs(bt ...BoqType) *Transform {
	t.Out = append(t.Out, bt...)
	return t
}

func (t Transform) TypeSignature() string {
	var b bytes.Buffer
	b.WriteString("[")
	for i, in := range t.In {
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(in.String())
	}
	b.WriteString("]")
	b.WriteString(" -> ")
	b.WriteString("[")
	for i, out := range t.Out {
		if i > 0 {
			b.WriteString(" ")
		}
		b.WriteString(out.String())
	}
	b.WriteString("]")
	return b.String()
}

type Axion struct {
	Val BoqType
}

func NewAxion(v BoqType) *Axion {
	return &Axion{
		Val: v,
	}
}

func (a Axion) TypeSignature() string {
	var b bytes.Buffer
	b.WriteString(a.Val.String())
	return b.String()
}

// Ensure Transform and Axion implement Template interface
var _ Template = (*Transform)(nil)
var _ Template = (*Axion)(nil)
