package look_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/adb/look"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const publishedChecksum = "a85700b741d3473ba1c6f6ab6ec12b8ac42b27abf8267570c49545c709a3c38d"

func TestTheHelperIsTheOneOfItsRelease(t *testing.T) {
	t.Parallel()
	if sum := sha256.Sum256(look.Helper); hex.EncodeToString(sum[:]) != publishedChecksum {
		t.Fatalf("the helper has the checksum %x, want %s", sum, publishedChecksum)
	}
	if !strings.Contains(look.License(), "Callstack") {
		t.Fatal("the license of the helper is missing")
	}
}

func window(kind, layer int, active bool, children string) string {
	return fmt.Sprintf(`<node window-type="%d" window-layer="%d" window-active="%t" class="android.widget.FrameLayout" package="com.example.shop" visible-to-user="true" enabled="true" bounds="[0,0][1080,2400]">%s</node>`, kind, layer, active, children)
}

func element(class, bounds, attributes string, children ...string) string {
	return fmt.Sprintf(`<node class="%s" visible-to-user="true" enabled="true" bounds="%s" %s>%s</node>`, class, bounds, attributes, strings.Join(children, ""))
}

func seen(t *testing.T, windows ...string) nodelink.ADBLook {
	t.Helper()
	read := nodelink.ADBLook{ScreenWidth: 1080, ScreenHeight: 2400}
	if err := look.AddElements(&read, []byte(adbtest.HelperOutput(1080, 2400, windows...))); err != nil {
		t.Fatal(err)
	}
	return read
}

func written(elements []nodelink.PhoneElement) []string {
	lines := make([]string, 0, len(elements))
	for _, element := range elements {
		line := element.Kind + " " + element.Label
		if element.Value != "" {
			line += "=" + element.Value
		}
		if len(element.States) > 0 {
			line += " (" + strings.Join(element.States, ",") + ")"
		}
		lines = append(lines, line)
	}
	return lines
}

func wantElements(t *testing.T, read nodelink.ADBLook, want ...string) {
	t.Helper()
	if got := written(read.Elements); !slices.Equal(got, want) {
		t.Fatalf("elements = %q\nwant %q", got, want)
	}
}

func TestWhatCanBePressedCarriesTheWordsInIt(t *testing.T) {
	t.Parallel()
	read := seen(t, window(1, 2, true, strings.Join([]string{
		element("android.widget.TextView", "[40,100][800,180]", `text="Orders &amp; bills" heading="true"`),
		element("android.view.ViewGroup", "[40,200][1040,400]", `clickable="true" resource-id="com.example.shop:id/row_1"`,
			element("android.widget.TextView", "[60,210][500,280]", `text="Coffee"`),
			element("android.widget.TextView", "[60,290][500,380]", `text="4.50"`),
			element("android.widget.Button", "[900,210][1030,380]", `clickable="true" content-desc="Remove"`)),
		element("android.widget.EditText", "[40,500][1040,600]", `editable="true" focused="true" hint="Search" hint-showing="false" text="tea"`),
		element("android.widget.EditText", "[40,620][1040,720]", `editable="true" password="true" hint="Password" text="•••"`),
		element("android.widget.Switch", "[40,800][1040,900]", `clickable="true" checked="false" text="News"`),
		element("android.widget.Button", "[40,1000][1040,1100]", `clickable="true" enabled="false" text="Pay"`),
	}, "")))
	wantElements(
		t, read,
		"heading Orders & bills", "item Coffee, 4.50", "button Remove", "field Search=tea (focused)", "field Password (password)", "switch News (off)", "button Pay (disabled)",
	)
	if row := read.Elements[1]; row.Name != "row_1" || row.Left != 40 || row.Bottom != 400 {
		t.Fatalf("the row = %+v", row)
	}
	if read.App != "com.example.shop" || read.Keyboard {
		t.Fatalf("look = %+v", read)
	}
}

func TestOnlyWhatIsInFrontCanBeNamed(t *testing.T) {
	t.Parallel()
	button := func(label string) string {
		return element("android.widget.Button", "[40,1000][1040,1100]", `clickable="true" text="`+label+`"`)
	}
	read := seen(
		t,
		window(1, 1, false, button("Behind")),
		window(1, 5, true, button("Allow")),
		window(2, 7, false, button("q")),
		window(3, 9, false, button("Message of Anna")),
	)
	wantElements(t, read, "button Allow")
	if !read.Keyboard {
		t.Fatal("the keyboard is not told")
	}
	wantElements(t, seen(t, window(1, 1, false, button("Behind")), window(3, 9, true, button("Shade"))), "button Shade")
}

func TestAFrameAroundThePageHidesNothing(t *testing.T) {
	t.Parallel()
	read := seen(t, window(1, 1, true, element(
		"android.view.ViewGroup", "[0,0][1080,2400]", `clickable="true"`,
		element("android.widget.TextView", "[40,100][800,180]", `text="Welcome"`),
		element("android.widget.ScrollView", "[0,200][1080,2000]", `scrollable="true" can-scroll-forward="true" can-scroll-backward="false"`,
			element("android.widget.TextView", "[40,300][800,380]", `text="Long text"`),
			element("android.widget.TextView", "[40,2500][800,2600]", `text="Below the screen"`)),
		element("android.widget.TextView", "[40,2100][800,2180]", `text="Hidden" visible-to-user="false"`),
	)))
	wantElements(t, read, "text Welcome", "list  (scrolls on)", "text Long text")
}

func TestAFullScreenHasALimit(t *testing.T) {
	t.Parallel()
	rows := strings.Repeat(element("android.widget.TextView", "[40,100][800,180]", `text="Row"`), 160)
	if read := seen(t, window(1, 1, true, rows)); len(read.Elements) != 150 || read.LeftOut != 10 {
		t.Fatalf("%d elements, %d left out", len(read.Elements), read.LeftOut)
	}
}

func TestTextsOfAppsCannotBreakTheTree(t *testing.T) {
	t.Parallel()
	read := seen(t, window(1, 1, true, element("android.widget.TextView", "[40,100][800,180]", "text=\"a\x01b&#10;\u202eevil "+strings.Repeat("x", 200)+"\"")))
	if len(read.Elements) != 1 {
		t.Fatalf("elements = %+v", read.Elements)
	}
	label := read.Elements[0].Label
	if !strings.HasPrefix(label, "ab evil xxx") || len([]rune(label)) != 120 {
		t.Fatalf("label = %q", label)
	}
}

func TestAnAnswerThatIsNotWholeIsRefused(t *testing.T) {
	t.Parallel()
	whole := adbtest.HelperOutput(1080, 2400, window(1, 1, true, strings.Repeat(element("a.TextView", "[0,0][9,9]", `text="x"`), 60)))
	for name, output := range map[string]string{
		"nothing":       "",
		"a lost part":   strings.Replace(whole, "chunkIndex=1", "chunkIndex=0", 1),
		"no base64":     strings.Replace(whole, "payloadBase64=", "payloadBase64=*", 1),
		"a failure":     strings.Replace(whole, "ok=true", "ok=false", 1),
		"no real tree":  adbtest.HelperOutput(1, 1, "<node>"),
		"no helper yet": "INSTRUMENTATION_STATUS: Error=Unable to find instrumentation info for: x",
	} {
		read := nodelink.ADBLook{ScreenWidth: 1080, ScreenHeight: 2400}
		if err := look.AddElements(&read, []byte(output)); err == nil {
			t.Errorf("%s was read as %+v", name, read)
		}
	}
}
