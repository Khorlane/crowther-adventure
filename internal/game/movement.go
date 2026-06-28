package game

import "fmt"

func (e *engine) arrive(location int) error {
	e.state.location = location
	lines := e.world.longDescriptions[location]
	if e.state.abbreviations[location] != 0 {
		if short := e.world.shortDescriptions[location]; len(short) > 0 {
			lines = short
		}
	}
	if len(lines) > 0 {
		if err := writeBlock(e.out, lines); err != nil {
			return err
		}
	}
	e.state.abbreviations[location] = (e.state.abbreviations[location] + 1) % 5

	for object := 1; object < len(e.state.placements); object++ {
		if e.state.placements[object] != location {
			continue
		}
		textID := object
		if e.state.properties[object] != 0 {
			textID += 100
		}
		if lines := e.world.objectDescriptions[textID]; len(lines) > 0 {
			if err := writeBlock(e.out, lines); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *engine) move(code int) error {
	if code == 57 {
		e.state.abbreviations[e.state.location] = 0
		return e.arrive(e.state.location)
	}

	for _, record := range e.world.travel[e.state.location] {
		if !acceptsMovement(record.movements, code) {
			continue
		}

		destination := record.destination
		if destination == 300 {
			destination = 6
			if e.random() > 0.5 {
				destination = 5
			}
		}
		if destination >= 300 {
			return fmt.Errorf("special destination %d is not implemented in this behavioral slice", destination)
		}

		e.state.previous = e.state.location
		return e.arrive(destination)
	}

	message := 12
	switch {
	case code >= 43 && code <= 46, code == 29, code == 30:
		message = 9
	case code == 7 || code == 8 || code == 36 || code == 37 || code == 68:
		message = 10
	case code == 11 || code == 19:
		message = 11
	case code == 48:
		message = 42
	case code == 17:
		message = 80
	}
	return e.speak(message)
}

func acceptsMovement(codes []int, wanted int) bool {
	for _, code := range codes {
		if code == 1 || code == wanted {
			return true
		}
	}
	return false
}
