package game

type state struct {
	location      int
	previous      int
	abbreviations map[int]int
	placements    [24]int
	properties    [24]int
}

func newState() state {
	result := state{
		location:      1,
		previous:      1,
		abbreviations: make(map[int]int),
	}

	initial := [...]int{
		0,
		3, 3, 8, 10, 11, 14, 13, 9, 15, 18,
		19, 17, 27, 28, 29, 30, 0, 0, 3, 3,
	}
	copy(result.placements[:], initial[:])
	return result
}
