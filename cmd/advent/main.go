package main

import (
	"fmt"
	"os"

	"github.com/Khorlane/crowther-adventure/internal/game"
)

func main() {
	if err := game.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
