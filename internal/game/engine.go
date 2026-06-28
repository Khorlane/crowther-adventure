package game

import (
	"bufio"
	"fmt"
	"io"
	"math/rand/v2"
)

// Run executes the currently implemented behavioral slice of Adventure.
func Run(in io.Reader, out io.Writer) error {
	return run(in, out, rand.Float64)
}

func run(in io.Reader, out io.Writer, random func() float64) error {
	engine := &engine{
		input:  bufio.NewScanner(in),
		out:    out,
		world:  loadWorld(),
		state:  newState(),
		random: random,
	}
	return engine.run()
}

type engine struct {
	input  *bufio.Scanner
	out    io.Writer
	world  world
	state  state
	random func() float64
}

func (e *engine) run() error {
	if err := e.speak(65); err != nil {
		return err
	}
	answer, ok, err := e.readCommand()
	if err != nil || !ok {
		return err
	}
	if answer.first != "NO" && answer.first != "N" {
		if err := e.speak(1); err != nil {
			return err
		}
	}

	if err := e.arrive(1); err != nil {
		return err
	}

	for {
		command, ok, err := e.readCommand()
		if err != nil || !ok {
			return err
		}
		if command.second != "" {
			return fmt.Errorf("two-word commands are not implemented in this behavioral slice")
		}

		code, found := e.world.vocabulary[command.first]
		if !found {
			if err := e.unknownWord(); err != nil {
				return err
			}
			continue
		}
		if code >= 1000 {
			return fmt.Errorf("vocabulary category for %q is not implemented in this behavioral slice", command.first)
		}
		if err := e.move(code); err != nil {
			return err
		}
	}
}

func (e *engine) readCommand() (command, bool, error) {
	if !e.input.Scan() {
		return command{}, false, e.input.Err()
	}
	return parseCommand(e.input.Text()), true, nil
}

func (e *engine) unknownWord() error {
	message := 60
	if e.random() > 0.8 {
		message = 61
	}
	if e.random() > 0.8 {
		message = 13
	}
	return e.speak(message)
}

func (e *engine) speak(id int) error {
	return writeBlock(e.out, e.world.messages[id])
}

func writeBlock(out io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(out, line); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(out)
	return err
}
