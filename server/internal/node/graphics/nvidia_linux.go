package graphics

import (
	"bytes"
	"encoding/csv"
	"strconv"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const mebibyte = 1 << 20

func readNvidia(told []byte) []nodelink.GraphicsVitals {
	table := csv.NewReader(bytes.NewReader(told))
	table.TrimLeadingSpace = true
	table.FieldsPerRecord = 4
	rows, err := table.ReadAll()
	if err != nil {
		return nil
	}
	cards := make([]nodelink.GraphicsVitals, 0, len(rows))
	for _, row := range rows {
		card := nodelink.GraphicsVitals{Name: row[0]}
		if busy, err := strconv.ParseFloat(row[1], 64); err == nil {
			card.BusyPercent = &busy
		}
		used, usedProblem := strconv.ParseInt(row[2], 10, 64)
		total, totalProblem := strconv.ParseInt(row[3], 10, 64)
		if usedProblem == nil && totalProblem == nil && total > 0 {
			card.Memory = &nodelink.MemoryVitals{UsedBytes: used * mebibyte, TotalBytes: total * mebibyte}
		}
		cards = append(cards, card)
	}
	return cards
}
