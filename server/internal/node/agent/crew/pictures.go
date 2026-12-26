package crew

import "github.com/xicko/tsynapse/server/internal/nodelink"

const pictureWords = "Shows a picture to the owner in the chat, on the phone and on the computer: a screenshot of what you built, a drawing or a photo. " +
	"Use it when the owner has to see something, not for every step. " +
	"It takes PNG, JPEG, GIF and WebP up to 10 MB, with at most 8,000 pixels on a side. For something to press or to read, a page is better."

type PictureAsk struct {
	Path string `json:"path" jsonschema:"a picture in the folder of this session"`
	Text string `json:"text" jsonschema:"one line that says what the picture shows"`
}

var pictureTools = []tool{acting[PictureAsk](nodelink.ShowPicture, "Show a picture", pictureWords)}
