# Pages and pictures that an agent shows

An agent can show an HTML page instead of a long text: a comparison, a chart, or choices with buttons. The page runs its own scripts and reaches nothing else, see [security](../security.md#pages-of-an-agent).

- **The tool `show_page`** is offered to every session except one that may only read, by the same MCP server as the tools of a crew. It takes the HTML itself or the path of a file. The node checks the page, sends it to the hub with `POST /agent-attachments`, and names it in `agent.crew`. The hub adds an event of the kind `page` with the title as its text and the page as its attachment. A node cannot send such an event itself, and an older app shows the title.
- **An address in an answer** opens the same way. `POST /agent-sessions/{sessionId}/pages` takes `file:///….html` or a path as the agent wrote it, and the hub asks the computer with `agent.page`. The hub keeps one copy for each address. The node gets the SHA-256 of that copy and answers with "unchanged" when the file is the same. A file that changed replaces the copy. When the computer is away, the answer is the copy with `kept: true`.
- **The content is on the disk of the hub,** like every attachment. The database has only the title, the address and the size in `agent_pages`. A page has at most 4 MB, and a session at most 100 MB of them. They go with the output of the session.
- **`GET /agent-pages/{pageId}/view`** is a small page of the hub with one frame, and `…/document` is the page of the agent for that frame. The page needs an address of its own, because the links to its own parts (`#second`) would leave a page that is written into the frame.
- **A page can offer a text,** when the app asks for it with `?replies=true`. The hub then puts a few lines before the page, so that `navigator.clipboard.writeText` hands the text to the frame instead. That is what the copy buttons of such pages call already. The view passes it on as `{ page: 'reply', text }`, at most 20,000 characters, with `postMessage` to the web app or to the `ReactNativeWebView` of the phone.

## In the app

`features/agents/pages` shows a page on a screen of its own on a phone, and beside the chat in a wide window. The code for the address and for the offered text is the same everywhere.

- **What opens a page:** the card of a `page` event, and an address in an answer: a link to an HTML file, `file://…`, a path that begins with `/` or `~/`, or a path in code marks. Other text stays text. The press opens the screen at once, which then waits for the computer and says why it gives nothing.
- **The frame** is an `iframe` on the web and in the desktop app, and `react-native-webview` on a phone. Both load the view of the hub.
- **An offered text** shows up below the page. A press puts it under what the message field has already. When the page covers the chat, the app then goes back to the chat.
- **Sharing** takes the page itself, with a policy in its first line that keeps it from the network in any browser. "Open in the browser" opens the view of the hub, which offers no text there.
- **The panel beside the chat** (`navigation/side-panel`) takes any content. It has its own width, which is kept like the width of the list, and leaves the chat at least 320 points. In a smaller window it covers the chat, and the chat stays loaded below it. The address has the page (`/agents?show=…&page=…`), so a reload shows it again.

## Pictures

An agent can show a screenshot of what it built, a drawing or a photo. It stands in the chat and opens large with a press.

- **The tool `show_picture`** is offered like `show_page`. It takes the path of a file and one line about it. The node reads the file (`node/agent/shown_files.go` has the rule for both tools), sends it with `POST /agent-attachments`, and names it in `agent.crew`. The hub finds its type in the bytes, as for every attachment, and adds an event of the kind `picture`. The line is its text, so an older app shows that.
- **The limits:** 10 MB and 8,000 pixels on a side for one picture, 20 in a turn, and 100 MB in a session. The agent hears which one it met. Pictures go with the output of the session.
- **In the app** (`features/agents/pictures`) each picture has the same height, whatever its shape, so that nothing moves when it arrives. "Picture from the agent" and the time are below it.
