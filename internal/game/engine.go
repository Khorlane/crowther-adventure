package game

import (
	"io"
)

// Run connects a command input stream to Adventure's output stream.
// Game behavior has not been implemented yet.
func Run(_ io.Reader, out io.Writer) error {
	_, err := io.WriteString(out, "NOT IMPLEMENTED\n")
	return err
}
