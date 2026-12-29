// Package plugincommands lets a Go program answer the commands of a searchpage plugin: the first
// argument names the command, its input comes as JSON and its output goes as JSON.
package plugincommands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

var errUnknownCommand = errors.New("the plugin has no such command")

type Command func(input io.Reader, output io.Writer) error

func CommandFrom[Input, Output any](outputFor func(Input) Output) Command {
	return func(input io.Reader, output io.Writer) error {
		var document Input
		if err := json.NewDecoder(input).Decode(&document); err != nil {
			return fmt.Errorf("read the input: %w", err)
		}
		if err := json.NewEncoder(output).Encode(outputFor(document)); err != nil {
			return fmt.Errorf("write the output: %w", err)
		}
		return nil
	}
}

func RunProcess(commands map[string]Command) {
	if err := Run(commands, os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func Run(
	commands map[string]Command,
	arguments []string,
	input io.Reader,
	output io.Writer,
) error {
	if len(arguments) == 0 {
		return errUnknownCommand
	}
	command, known := commands[arguments[0]]
	if !known {
		return fmt.Errorf("%w: %s", errUnknownCommand, arguments[0])
	}
	return command(input, output)
}
