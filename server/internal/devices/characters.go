package devices

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const noCharacter = "none"

var characters = []string{
	"chinchilla-cat",
	"t-rex",
	"orange-tabby",
	"penguin",
	"axolotl",
	"dragon",
	"brachiosaurus",
	"owl",
	"husky",
	"frog",
	"black-cat",
	"red-panda",
	"triceratops",
	"horse",
	"calico-cat",
	"stegosaurus",
	"tiger",
	"russian-blue",
	"capybara",
	"corgi",
	"siamese-cat",
	"black-horse",
	"serval",
	"shiba",
	"caracal",
}

type wearers struct {
	present int
	gone    int
}

func giveCharacters(ctx context.Context, queries *store.Queries) (int, error) {
	rows, err := queries.ListCharacters(ctx)
	if err != nil {
		return 0, fmt.Errorf("read the characters of the devices: %w", err)
	}
	given := charactersFor(rows)
	for _, row := range given {
		if err := queries.GiveCharacter(ctx, row); err != nil {
			return 0, fmt.Errorf("give a device its character: %w", err)
		}
	}
	return len(given), nil
}

func charactersFor(rows []store.ListCharactersRow) []store.GiveCharacterParams {
	worn := make(map[string]wearers, len(characters))
	for _, row := range rows {
		current := worn[row.Character]
		if row.Present {
			current.present++
		} else {
			current.gone++
		}
		worn[row.Character] = current
	}
	var given []store.GiveCharacterParams
	for _, row := range rows {
		if !row.Present || row.Character != "" {
			continue
		}
		free := slices.MinFunc(characters, func(one, other string) int {
			return cmp.Or(
				cmp.Compare(worn[one].present, worn[other].present),
				cmp.Compare(worn[one].gone, worn[other].gone),
			)
		})
		worn[free] = wearers{present: worn[free].present + 1, gone: worn[free].gone}
		given = append(given, store.GiveCharacterParams{DeviceID: row.ID, Character: free})
	}
	return given
}
