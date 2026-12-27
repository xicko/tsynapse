package crew

import "github.com/xicko/tsynapse/server/internal/nodelink"

const pageWords = "Shows an HTML page or a Markdown document to the owner, as a card in the chat that opens on the phone and on the computer. " +
	"Use it only when a page says it better than your answer: a comparison, a drawing, a chart, choices that the owner has to make, or a longer document that the owner wants to keep. " +
	"An HTML page is one file with its styles, scripts and pictures (as data) inside, because it reaches no network and no storage. It has to fit a narrow screen, in light and dark. " +
	"When a button calls navigator.clipboard.writeText, the app offers that text to the owner as the next message to you. " +
	"An HTML or Markdown file that you wrote in this session opens in the same way when your answer names it with its path. The app lists everything that you leave like this."

type PageAsk struct {
	Title string `json:"title,omitempty" jsonschema:"what the card in the chat says. Without it, the title of the page"`
	Path  string `json:"path,omitempty" jsonschema:"an HTML or Markdown file in the folder of this session"`
	HTML  string `json:"html,omitempty" jsonschema:"the whole page, instead of a path"`
}

var pageTools = []tool{acting[PageAsk](nodelink.ShowPage, "Show a page", pageWords)}
