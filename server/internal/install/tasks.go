package install

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/xicko/tsynapse/server/internal/installed"
)

const (
	taskName     = "tsynapse node"
	taskFileName = "task.xml"

	commandPrompt = `%SystemRoot%\System32\cmd.exe`
)

type taskScheduler struct {
	computer Computer
}

func (t taskScheduler) task(node service) string {
	arguments := make([]string, 0, len(node.arguments))
	for _, argument := range node.arguments {
		arguments = append(arguments, `"`+argument+`"`)
	}
	place := t.computer.Place()
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Links this computer to its tsynapse hub</Description>
  </RegistrationInfo>
  <Triggers>
    <BootTrigger>
      <Enabled>true</Enabled>
    </BootTrigger>
    <TimeTrigger>
      <Repetition>
        <Interval>PT1M</Interval>
        <StopAtDurationEnd>false</StopAtDurationEnd>
      </Repetition>
      <StartBoundary>2026-01-01T00:00:00</StartBoundary>
      <Enabled>true</Enabled>
    </TimeTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">
      <UserId>%s</UserId>
      <LogonType>S4U</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>5</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>%s</Arguments>
    </Exec>
    <Exec>
      <Command>%s</Command>
      <Arguments>%s</Arguments>
    </Exec>
  </Actions>
</Task>
`, escapeXML(t.computer.account.ID), escapeXML(commandPrompt), escapeXML(bringBackWhenMissing(place.Program(), place.Previous())), escapeXML(node.program), escapeXML(strings.Join(arguments, " ")))
}

func bringBackWhenMissing(program, previous string) string {
	return fmt.Sprintf(`/d /s /c "if not exist "%[1]s" if exist "%[2]s" move "%[2]s" "%[1]s""`, program, previous)
}

func (t taskScheduler) apply(ctx context.Context, node service, _ reporter) error {
	path := filepath.Join(t.computer.folder(), taskFileName)
	if err := os.WriteFile(path, encodeUTF16(t.task(node)), 0o600); err != nil {
		return fmt.Errorf("write the task: %w", err)
	}
	_, creating := t.control(ctx, "/Create", "/TN", taskName, "/XML", path, "/F")
	if err := errors.Join(creating, installed.Remove(path)); err != nil {
		return err
	}
	_, _ = t.control(ctx, "/End", "/TN", taskName)
	_, err := t.control(ctx, "/Run", "/TN", taskName)
	return err
}

func (t taskScheduler) control(ctx context.Context, arguments ...string) (string, error) {
	return t.computer.run(ctx, "schtasks", arguments...)
}

func (t taskScheduler) forget(ctx context.Context, _ reporter) error {
	if _, missing := t.control(ctx, "/Query", "/TN", taskName); missing == nil {
		_, _ = t.control(ctx, "/End", "/TN", taskName)
		_, err := t.control(ctx, "/Delete", "/TN", taskName, "/F")
		return err
	}
	return nil
}

func (t taskScheduler) stop(context.Context) error {
	return nil
}

func encodeUTF16(text string) []byte {
	encoded := []byte{0xff, 0xfe}
	for _, unit := range utf16.Encode([]rune(strings.ReplaceAll(text, "\n", "\r\n"))) {
		encoded = binary.LittleEndian.AppendUint16(encoded, unit)
	}
	return encoded
}
