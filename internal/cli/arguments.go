package cli

type ValueType string

const (
	Int    ValueType = "int"
	String ValueType = "string"
)

type Argument struct {
	name      string
	valueType ValueType
	optional  bool
	accepted  []any
}

func (a *Argument) Optional() *Argument {
	a.optional = true
	return a
}

func (a *Argument) Accepted(values ...any) *Argument {
	a.accepted = values
	return a
}
