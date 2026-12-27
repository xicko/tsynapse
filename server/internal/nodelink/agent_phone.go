package nodelink

import (
	"slices"
	"time"
)

const (
	MethodADBLook = "adb.look"

	LongestLook = 60 * time.Second
)

const (
	PhoneList     = "list_phones"
	PhoneTake     = "take_phone"
	PhoneGiveBack = "give_back_phone"
	PhoneInstall  = "install_app"
	PhoneLook     = "look_at_phone"
	PhoneOpen     = "open_app"
	PhoneTap      = "tap"
	PhoneType     = "type_text"
	PhoneSwipe    = "swipe"
	PhonePress    = "press_key"
	PhonePick     = "pick_file"
	PhonePermit   = "answer_permission"
	PhoneLog      = "read_app_log"
)

var phoneTools = []string{PhoneList, PhoneTake, PhoneGiveBack, PhoneInstall, PhoneLook, PhoneOpen, PhoneTap, PhoneType, PhoneSwipe, PhonePress, PhonePick, PhonePermit, PhoneLog}

func IsPhoneTool(name string) bool {
	return slices.Contains(phoneTools, name)
}

type PhoneTakeAsk struct {
	Phone       string `json:"phone,omitempty" jsonschema:"the name of the phone, as list_phones gives it. Without it, one that is free"`
	WaitSeconds int    `json:"wait_seconds,omitempty" jsonschema:"how long to wait at most when it is taken, up to 240"`
}

type PhoneInstallAsk struct {
	File string `json:"file" jsonschema:"the path of the APK on your computer, in the folder of your session"`
}

type PhoneOpenAsk struct {
	App string `json:"app" jsonschema:"the package name of the app, such as com.example.app"`
}

type PhoneTapAsk struct {
	Element string `json:"element,omitempty" jsonschema:"the short name of an element in the last answer, such as e7"`
	X       *int   `json:"x,omitempty" jsonschema:"in pixels of the last picture, when there is no element to name"`
	Y       *int   `json:"y,omitempty" jsonschema:"in pixels of the last picture"`
	Long    bool   `json:"long,omitempty" jsonschema:"true to press for a second"`
}

type PhoneTypeAsk struct {
	Text  string `json:"text" jsonschema:"only letters, digits and signs of ASCII"`
	Enter bool   `json:"enter,omitempty" jsonschema:"true to press Enter afterwards"`
}

type PhoneSwipeAsk struct {
	Direction    string `json:"direction,omitempty" jsonschema:"where the finger moves: up, down, left or right. up shows what is further down"`
	Element      string `json:"element,omitempty" jsonschema:"the element to swipe on, such as a list. Without it, the middle of the screen"`
	X            *int   `json:"x,omitempty" jsonschema:"where the finger begins, in pixels of the last picture. With y, to_x and to_y it counts instead of a direction"`
	Y            *int   `json:"y,omitempty"`
	ToX          *int   `json:"to_x,omitempty" jsonschema:"where the finger ends"`
	ToY          *int   `json:"to_y,omitempty"`
	Milliseconds int    `json:"milliseconds,omitempty" jsonschema:"how long the movement takes, 50 to 5000. Without it, 300"`
}

type PhonePressAsk struct {
	Key string `json:"key" jsonschema:"back, home, recents, menu, enter, delete, tab, escape, up, down, left or right"`
}

type PhonePickAsk struct {
	File string `json:"file,omitempty" jsonschema:"the path of the file on your computer, in the folder of your session. Without it, the picker closes and nothing is chosen"`
}

type PhonePermitAsk struct {
	Allow bool `json:"allow" jsonschema:"true to allow what the app asks for, false to deny it"`
}

type PhoneLogAsk struct {
	App   string `json:"app" jsonschema:"the package name of the app"`
	Lines int    `json:"lines,omitempty" jsonschema:"how many of the last lines, up to 500. Without it, 100"`
}

type ADBLookAsk struct {
	Serial      string `json:"serial"`
	LongestSide int    `json:"longestSide"`
}

type ADBLook struct {
	Picture      []byte         `json:"picture"`
	Width        int            `json:"width"`
	Height       int            `json:"height"`
	ScreenWidth  int            `json:"screenWidth"`
	ScreenHeight int            `json:"screenHeight"`
	App          string         `json:"app,omitempty"`
	Keyboard     bool           `json:"keyboard,omitempty"`
	Elements     []PhoneElement `json:"elements,omitempty"`
	LeftOut      int            `json:"leftOut,omitempty"`
	Unreadable   bool           `json:"unreadable,omitempty"`
	WantsFile    bool           `json:"wantsFile,omitempty"`
	Permission   string         `json:"permission,omitempty"`
}

type PhoneElement struct {
	Kind   string   `json:"kind"`
	Label  string   `json:"label,omitempty"`
	Value  string   `json:"value,omitempty"`
	Name   string   `json:"name,omitempty"`
	States []string `json:"states,omitempty"`
	Left   int      `json:"left"`
	Top    int      `json:"top"`
	Right  int      `json:"right"`
	Bottom int      `json:"bottom"`
}

func (e PhoneElement) Middle() (x, y int) {
	return (e.Left + e.Right) / 2, (e.Top + e.Bottom) / 2
}
