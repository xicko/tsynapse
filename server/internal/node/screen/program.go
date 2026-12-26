package screen

import (
	"crypto/rand"
	_ "embed"
	"encoding/binary"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	programVersion  = "5.2"
	programChecksum = "24c077cb675b72adfa759e9d46a561585201a999fba172e196de85c71aae7e56"
	programClass    = "com.genymobile.scrcpy.Server"
	programFolder   = "/data/local/tmp/"
	programNotice   = "The server part of scrcpy " + programVersion + ", unchanged (Apache-2.0) https://github.com/Genymobile/scrcpy\n\n"
)

//go:embed scrcpy/scrcpy-server
var program []byte

//go:embed scrcpy/LICENSE
var programLicense string

func License() string {
	return programNotice + programLicense
}

func newRunID() string {
	var random [4]byte
	_, _ = rand.Read(random[:])
	return fmt.Sprintf("%08x", binary.BigEndian.Uint32(random[:])>>1)
}

func socketName(runID string) string {
	return "localabstract:scrcpy_" + runID
}

const (
	askWakefulness = `state=$(dumpsys power </dev/null 2>/dev/null | grep -m1 -o 'mWakefulness=[A-Za-z]*'); echo "$state"; `
	assumeAwake    = `state=; echo; `
	assumeAsleep   = `state=mWakefulness=Asleep; echo "$state"; `

	keepAwake = "stay"
)

func startCommand(runID string, quality nodelink.ScreenQuality, wakefulness string) string {
	path := programFolder + "tsynapse-screen-" + runID + ".jar"
	return fmt.Sprintf(
		`%s head -c %d >%s; CLASSPATH=%s app_process / %s %s scid=%s log_level=error `+
			`tunnel_forward=true send_device_meta=false audio=false clipboard_autosync=false keep_active=true `+
			`max_size=%d video_bit_rate=%d max_fps=%d </dev/null & `+
			`read -r last; kill $! 2>/dev/null; wait; rm -f %s; `+
			`case "$last$state" in mWakefulness=Asleep|mWakefulness=Dozing) sleep 0.3; input keyevent KEYCODE_SLEEP;; esac`,
		wakefulness, len(program), path, path, programClass, programVersion, runID,
		quality.LongestSide, quality.BitRate, quality.FramesPerSecond, path,
	)
}

func isAsleep(wakefulness string) bool {
	return wakefulness == "mWakefulness=Asleep" || wakefulness == "mWakefulness=Dozing"
}
