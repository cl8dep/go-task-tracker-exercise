package cli

import (
	"fmt"
	"slices"
	"strconv"
	customerrors "tasktracker/internal/errors"
)

type Command struct {
	name      string
	usage     string
	arguments []*Argument
	handler   func(args *Args) error
}

func (command *Command) AddArgument(name string, valueType ValueType) *Argument {
	argument := &Argument{
		name:      name,
		valueType: valueType,
	}

	command.arguments = append(command.arguments, argument)

	return argument
}

func (command *Command) Validate(args []string) (*Args, error) {
	required := 0
	for _, a := range command.arguments {
		if !a.optional {
			required++
		}
	}

	if len(args) < required || len(args) > len(command.arguments) {
		return nil, fmt.Errorf("invalid usage. Usage: %s", command.usage)
	}

	fnArgs := NewArgs()

	for index, raw := range args {
		c := command.arguments[index]

		var value any
		switch c.valueType {
		case Int:
			n, err := strconv.Atoi(raw)
			if err != nil {
				return nil, &customerrors.ArgumentValidationError{
					Message: fmt.Sprintf("%s must be a number, got %q", c.name, raw),
					Cause:   err,
				}
			}
			value = n
		case String:
			value = raw
		default:
			return nil, fmt.Errorf("argument %s has unsupported type %q", c.name, c.valueType)
		}

		if len(c.accepted) > 0 && !slices.Contains(c.accepted, value) {
			return nil, &customerrors.ArgumentValidationError{
				Message: fmt.Sprintf("%s must be one of %v, got %q", c.name, c.accepted, raw),
			}
		}

		fnArgs.Add(c.name, value)
	}

	return &fnArgs, nil
}
