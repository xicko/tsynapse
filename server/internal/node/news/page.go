package news

import (
	"bytes"
	"encoding/json"
	"errors"
)

const mostItems = 1000

type page[Item any] struct {
	Items      items[Item] `json:"items"`
	NextCursor string      `json:"nextCursor"`
}

type items[Item any] []Item

func (i *items[Item]) UnmarshalJSON(content []byte) error {
	*i = nil
	members := json.NewDecoder(bytes.NewReader(content))
	start, err := members.Token()
	if err != nil || start == nil {
		return err
	}
	if start != json.Delim('[') {
		return errors.New("the list is something else")
	}
	for members.More() {
		if len(*i) == mostItems {
			return errors.New("the list has too many items")
		}
		var item Item
		if err := members.Decode(&item); err != nil {
			return err
		}
		*i = append(*i, item)
	}
	return nil
}
