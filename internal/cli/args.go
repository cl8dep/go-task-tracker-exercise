package cli

type Args struct {
	values map[string]any
}

func (a Args) Add(name string, value any) {
	a.values[name] = value
}

func (a *Args) Get[T any](name string) T {
	v, _ := a.values[name].(T)
	return v
}

func NewArgs() Args {
	return Args{
		values: make(map[string]any),
	}
}
