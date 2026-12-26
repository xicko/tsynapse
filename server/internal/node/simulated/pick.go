package simulated

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	chosenName   = "chosen.part"
	chosenFolder = "/sdcard/Download/"
	longestName  = 100
)

func (p *Phones) PickNothing(ctx context.Context, phoneID string) (done nodelink.AgentSimulatedDone, err error) {
	err = p.whileAsked(ctx, phoneID, aboutFile, func(held *phone) (err error) {
		done, err = p.answer(ctx, held, isCancelled, pick, pickCancel)
		return err
	})
	return done, err
}

func (p *Phones) Pick(ctx context.Context, phoneID, name string, content io.Reader) (done nodelink.AgentSimulatedDone, err error) {
	place := chosenFolder + nameOnPhone(name)
	err = p.whileAsked(ctx, phoneID, aboutFile, func(held *phone) (err error) {
		if err := p.put(ctx, held, filepath.Join(p.folder, phoneID), place, content); err != nil {
			return err
		}
		done, err = p.answer(ctx, held, isPicked, pick, place)
		return err
	})
	return done, err
}

func (p *Phones) put(ctx context.Context, held *phone, folder, place string, content io.Reader) (err error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("open the folder of a simulated phone: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.Create(chosenName)
	if err != nil {
		return fmt.Errorf("keep a file for a simulated phone: %w", err)
	}
	defer func() { err = errors.Join(err, root.Remove(chosenName)) }()
	_, err = io.Copy(file, content)
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("keep a file for a simulated phone: %w", err)
	}
	return held.drive.PushFile(ctx, held.serial, filepath.Join(folder, chosenName), place)
}

func nameOnPhone(name string) string {
	kept := strings.Map(func(character rune) rune {
		switch {
		case character >= 'a' && character <= 'z', character >= 'A' && character <= 'Z', character >= '0' && character <= '9', strings.ContainsRune("._-", character):
			return character
		default:
			return '_'
		}
	}, name)
	return kept[max(0, len(kept)-longestName):]
}
