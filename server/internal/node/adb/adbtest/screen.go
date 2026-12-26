package adbtest

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
)

const pieceSize = 2048

func (p *Phone) Screen(width, height int) {
	p.t.Helper()
	drawn := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := range width {
		drawn.Set(x, height/2, color.White)
	}
	var written bytes.Buffer
	if err := png.Encode(&written, drawn); err != nil {
		p.t.Fatal(err)
	}
	p.write("screen.png", written.String())
}

func (p *Phone) Tree(width, height int, windows ...string) {
	p.t.Helper()
	p.write("tree", HelperOutput(width, height, windows...))
}

func (p *Phone) Dump(nodes ...string) {
	p.t.Helper()
	p.write("dump", `<?xml version='1.0' encoding='UTF-8' standalone='yes' ?><hierarchy rotation="0">`+strings.Join(nodes, "")+"</hierarchy>UI hierchary dumped to: /dev/tty\n")
}

func (p *Phone) RefuseAnswers(output string) {
	p.t.Helper()
	p.write("simulator-refuses", output+"\n")
}

func (p *Phone) RefuseInstall(output string) {
	p.t.Helper()
	p.write("install-failure", output+"\n")
}

func (p *Phone) Log(lines ...string) {
	p.t.Helper()
	p.write("log", strings.Join(lines, "\n")+"\n")
}

func HelperOutput(width, height int, windows ...string) string {
	tree := []byte(`<?xml version="1.0" encoding="UTF-8"?><hierarchy rotation="0">` + strings.Join(windows, "") + `</hierarchy>`)
	count := (len(tree) + pieceSize - 1) / pieceSize
	var output strings.Builder
	for index := range count {
		piece := tree[index*pieceSize : min(len(tree), (index+1)*pieceSize)]
		fmt.Fprintf(&output, "INSTRUMENTATION_STATUS: agentDeviceProtocol=android-snapshot-helper-v1\nINSTRUMENTATION_STATUS: chunkCount=%d\n", count)
		fmt.Fprintf(&output, "INSTRUMENTATION_STATUS: chunkIndex=%d\nINSTRUMENTATION_STATUS: payloadBase64=%s\nINSTRUMENTATION_STATUS_CODE: 1\n", index, base64.StdEncoding.EncodeToString(piece))
	}
	fmt.Fprintf(&output, "INSTRUMENTATION_RESULT: displayHeight=%d\nINSTRUMENTATION_RESULT: displayWidth=%d\nINSTRUMENTATION_RESULT: ok=true\nINSTRUMENTATION_CODE: 0\n", height, width)
	return output.String()
}
