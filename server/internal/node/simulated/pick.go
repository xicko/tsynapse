package simulated

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	chosenName   = "chosen.part"
	chosenFolder = "/sdcard/Download/"
	longestName  = 100
	pickerLines  = 200

	simulator   = "apksim"
	pick        = "pick"
	pickCancel  = "cancel"
	isPicked    = "picked"
	isCancelled = "cancelled"
)

var (
	pickerWaits    = regexp.MustCompile(`(?m)^\[apksim\] file picker waiting`)
	pickerAnswered = regexp.MustCompile(`(?m)^\[apksim\] control [0-9:]+ pick `)

	errNoPicker = nodelink.Errorf(nodelink.CodeInvalid, "no app on the simulated phone waits for a file. Tap what opens the picker first")
)

func wantsFile(log string) bool {
	waits := pickerWaits.FindAllStringIndex(log, -1)
	return len(waits) > 0 && !pickerAnswered.MatchString(log[waits[len(waits)-1][1]:])
}

func (p *Phones) wantsFile(ctx context.Context, held *phone) bool {
	log, err := p.docker.log(ctx, held.name, pickerLines)
	return err == nil && wantsFile(log)
}

func (p *Phones) withPicker(ctx context.Context, phoneID string, do func(held *phone) error) error {
	return p.with(ctx, phoneID, func(held *phone) error {
		if !p.wantsFile(ctx, held) {
			return errNoPicker
		}
		return do(held)
	})
}

func (p *Phones) PickNothing(ctx context.Context, phoneID string) (done nodelink.AgentSimulatedDone, err error) {
	err = p.withPicker(ctx, phoneID, func(held *phone) (err error) {
		done, err = p.answerPicker(ctx, held, pickCancel, isCancelled)
		return err
	})
	return done, err
}

func (p *Phones) Pick(ctx context.Context, phoneID, name string, content io.Reader) (done nodelink.AgentSimulatedDone, err error) {
	place := chosenFolder + nameOnPhone(name)
	err = p.withPicker(ctx, phoneID, func(held *phone) (err error) {
		if err := p.put(ctx, held, filepath.Join(p.folder, phoneID), place, content); err != nil {
			return err
		}
		done, err = p.answerPicker(ctx, held, place, isPicked)
		return err
	})
	return done, err
}

func (p *Phones) answerPicker(ctx context.Context, held *phone, answer, accepted string) (done nodelink.AgentSimulatedDone, err error) {
	result, err := held.drive.Do(ctx, held.serial, nodelink.LongestSimulatedStep, "shell", quoted(simulator, pick, answer))
	if err != nil {
		return done, err
	}
	done.IsRefused = result.ExitCode != 0 || result.TimedOut || !strings.HasPrefix(result.Output, accepted)
	return done, nil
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
