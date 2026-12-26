package look

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strconv"
)

const (
	helperVersion  = "0.22.14"
	helperChecksum = "a85700b741d3473ba1c6f6ab6ec12b8ac42b27abf8267570c49545c709a3c38d"
	helperNotice   = "The snapshot helper of agent-device " + helperVersion + ", unchanged (MIT) https://github.com/callstack/agent-device\n\n"

	Command = "am instrument -w -e waitForIdleTimeoutMs 500 -e waitForIdleQuietMs 100 -e timeoutMs 8000 -e maxDepth 128 -e maxNodes 5000 " +
		"com.callstack.agentdevice.snapshothelper/.SnapshotInstrumentation </dev/null"

	mostPieces = 8192
)

var (
	//go:embed helper/snapshot-helper.apk
	Helper []byte
	//go:embed helper/LICENSE
	helperLicense string

	ErrNoHelper = errors.New("the phone does not have the helper that reads its screen")

	statusMark = []byte("INSTRUMENTATION_STATUS: ")
	resultMark = []byte("INSTRUMENTATION_RESULT: ")
	missing    = [][]byte{[]byte("Unable to find instrumentation"), []byte("INSTRUMENTATION_FAILED")}
)

func License() string {
	return helperNotice + helperLicense
}

type told struct {
	ok     bool
	reason string
	width  int
	height int
	tree   []byte
}

func NeedsHelper(output []byte) bool {
	return slices.ContainsFunc(missing, func(words []byte) bool { return bytes.Contains(output, words) })
}

func readOutput(output []byte) (told, error) {
	if NeedsHelper(output) {
		return told{}, ErrNoHelper
	}
	var read told
	pieces := map[int][]byte{}
	piece, count := 0, 0
	for line := range bytes.Lines(output) {
		line = bytes.TrimRight(line, "\r\n")
		if status, isStatus := bytes.CutPrefix(line, statusMark); isStatus {
			key, value, _ := bytes.Cut(status, []byte("="))
			switch string(key) {
			case "chunkIndex":
				piece = number(value)
			case "chunkCount":
				count = number(value)
			case "payloadBase64":
				decoded, err := base64.StdEncoding.DecodeString(string(value))
				if err != nil {
					return told{}, fmt.Errorf("read what the phone tells about its screen: %w", err)
				}
				pieces[piece] = decoded
			}
			continue
		}
		if result, isResult := bytes.CutPrefix(line, resultMark); isResult {
			key, value, _ := bytes.Cut(result, []byte("="))
			switch string(key) {
			case "ok":
				read.ok = string(value) == "true"
			case "errorType":
				read.reason = string(value)
			case "displayWidth":
				read.width = number(value)
			case "displayHeight":
				read.height = number(value)
			}
		}
	}
	if !read.ok {
		return told{}, fmt.Errorf("the helper on the phone could not read the screen: %q", read.reason)
	}
	if count < 1 || count > mostPieces || len(pieces) != count {
		return told{}, fmt.Errorf("%d of %d parts of the screen arrived", len(pieces), count)
	}
	for index := range count {
		read.tree = append(read.tree, pieces[index]...)
	}
	return read, nil
}

func number(text []byte) int {
	read, err := strconv.Atoi(string(text))
	if err != nil {
		return -1
	}
	return read
}
