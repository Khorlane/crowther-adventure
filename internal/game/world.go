package game

import "github.com/Khorlane/crowther-adventure/internal/generated"

type travelRecord struct {
	destination int
	movements   []int
}

type world struct {
	longDescriptions   map[int][]string
	shortDescriptions  map[int][]string
	objectDescriptions map[int][]string
	messages           map[int][]string
	travel             map[int][]travelRecord
	vocabulary         map[string]int
}

func loadWorld() world {
	result := world{
		longDescriptions:   make(map[int][]string),
		shortDescriptions:  make(map[int][]string),
		objectDescriptions: make(map[int][]string),
		messages:           make(map[int][]string),
		travel:             make(map[int][]travelRecord),
		vocabulary:         make(map[string]int),
	}

	for _, line := range generated.LongDescriptions {
		result.longDescriptions[line.ID] = append(result.longDescriptions[line.ID], line.Text)
	}
	for _, line := range generated.ShortDescriptions {
		result.shortDescriptions[line.ID] = append(result.shortDescriptions[line.ID], line.Text)
	}
	for _, line := range generated.Messages {
		result.messages[line.ID] = append(result.messages[line.ID], line.Text)
	}

	objectRecords := make(map[int][]string)
	for _, line := range generated.ObjectDescriptions {
		objectRecords[line.ID] = append(objectRecords[line.ID], line.Text)
	}
	for id, lines := range objectRecords {
		switch {
		case id >= 200:
			result.objectDescriptions[id-200] = lines
			result.objectDescriptions[id-100] = lines
		default:
			result.objectDescriptions[id] = lines
		}
	}

	for _, record := range generated.Travel {
		result.travel[record.SourceRoom] = append(result.travel[record.SourceRoom], travelRecord{
			destination: record.Destination,
			movements:   append([]int(nil), record.MovementCodes...),
		})
	}
	for _, record := range generated.Vocabulary {
		if _, exists := result.vocabulary[record.Token]; !exists {
			result.vocabulary[record.Token] = record.Code
		}
	}
	return result
}
