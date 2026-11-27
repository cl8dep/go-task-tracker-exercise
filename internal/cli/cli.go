package cli

import "errors"

type Cli struct {
	commands []*Command
}

func (cli *Cli) AddCommand(name string, usage string, handler func(args *Args) error) *Command {
	command := &Command{
		name:    name,
		usage:   usage,
		handler: handler,
	}
	cli.commands = append(cli.commands, command)

	return command
}

func (cli *Cli) Run(args []string) error {
	if len(args) == 0 {
		return errors.New("Missing arguments")
	}

	commandCandidate := args[0]
	var selectedCommand *Command = nil

	for _, command := range cli.commands {
		if command.name == commandCandidate {
			selectedCommand = command
		}
	}

	if selectedCommand == nil {
		return errors.New("Unknown command")
	}

	fnArguments, err := selectedCommand.Validate(args[1:])

	if err != nil {
		return err
	}

	fnErr := selectedCommand.handler(fnArguments)

	return fnErr
}
