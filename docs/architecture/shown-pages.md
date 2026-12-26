# Pages, pictures and web pages that an agent shows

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
- **In a wide window** it stands in [the panel beside the chat](agent-pages.md#the-panel-beside-the-chat).

## Pages in Files and in an attachment

An HTML file opens in the same view, wherever it came from. `features/page-view` has the frame, the head and the offered text, and `server/internal/lockedpage` the lock.

- **Which files:** `.html` and `.htm` with text, at most 16 MB. The hub says it with `isPage`, so an older hub offers nothing that it cannot show. A page in another encoding is sent in UTF-8.
- **In Files** a file has "Open the page" in its details and in its menu. On a phone the page fills the screen, and "Details" leads to download, share and "Open in another app". In a wide window it stands beside the details (`/storage?show=…&page=…`).
- **An attached page in a chat** opens like a page of the agent, and its text goes into the message field.
- **The notice about a received file** on an Android phone opens a page in the app, by a press on it and by "Open". Every other file opens as before.
- **A press under "Arrived"** opens a page in the app, too. "Open in another app" is in its menu.
- **Without the hub** there is no locked view. When the page came from the notice or from "Arrived" and the hub does not answer, no longer has the file or does not call it a page, the copy on the phone opens in another app, as every other file. The page has the button "Open the copy on this phone" then.
- **A text that such a page offers** is only copied, after a press, because there is no chat to put it in.

## Pictures

An agent can show a screenshot of what it built, a drawing or a photo. It stands in the chat and opens large with a press.

- **The tool `show_picture`** is offered like `show_page`. It takes the path of a file and one line about it. The node reads the file (`node/agent/shown_files.go` has the rule for both tools), sends it with `POST /agent-attachments`, and names it in `agent.crew`. The hub finds its type in the bytes, as for every attachment, and adds an event of the kind `picture`. The line is its text, so an older app shows that.
- **The limits:** 10 MB and 8,000 pixels on a side for one picture, 20 in a turn, and 100 MB in a session. The agent hears which one it met. Pictures go with the output of the session.
- **In the app** (`features/agents/pictures`) each picture has the same height, whatever its shape, so that nothing moves when it arrives. "Picture from the agent" and the time are below it.

## Web pages that an agent runs

An agent that builds a web page starts a server for it, such as `vite` on `localhost:5173`. The app names each such address above the message field, and a press opens it in the browser of the device that somebody holds. Nothing has to be set up, neither by the agent nor by the owner.

- **What runs is found, not told.** The app asks `GET /agent-sessions/{sessionId}/sites` when the session opens, when its state changes, and every 20 seconds while it is on the screen. The hub asks the computer with `agent.sites`. The node lists the ports on which programs of this session listen (`node/processes`), and keeps those whose address was written in the session, by the agent or in the output of a program (`node/agent/sites/named.go`). It sends nothing to them, so it does not know their titles.
- **A door in the node.** `POST …/sites/{port}/views` lets the node open a free port on its Tailscale address (`agent.openSite`), with `httputil.ReverseProxy` behind it. The answer is an address that works only on the device that asked, see [security](../security.md#web-pages-that-an-agent-runs). For the program the visitor comes from `localhost`: `Host`, `Origin` and `Referer` are written again, and an address in `Location` comes back to the door. Sockets pass, so a page reloads when the agent changes it.
- **On the computer of the agent itself** there is no door. The address is `http://localhost:5173/`.
- **A link in an answer** to `http://localhost:…`, `127.0.0.1`, `0.0.0.0` or `[::1]` opens the same way, with its path, also when nothing above the message field names it. In code marks it is a link, too. It asks first when its text names another address.
- **It ends** 30 minutes after the last request, 12 hours after the last press, with the session, or when somebody presses "Close". A computer has at most 5 doors, and a sixth takes the place of the one that rested longest. An agent whose page was asked for in that time is not closed for being idle.

What does not work through a door, because the browser sees plain `http` and another address than the program expects:

- the camera, the microphone, the clipboard and service workers, which browsers allow only with `https` or on `localhost`,
- a script that calls another port by its name, such as `http://localhost:3000/api`. The proxy of the development server (`server.proxy` in Vite) solves this, and so does a relative address,
- a cookie that a script of the page writes itself. The program gets only cookies that it set in an answer, so a login that a script keeps in `document.cookie` does not reach it,
- a form of a page that sends no `Referer` at all (`no-referrer`), because its `Origin` is `null`,
- a server that speaks only `https`, and one inside a container with a network of its own,
- anything, when a firewall or an access rule of the tailnet closes the free ports of the computer. The door takes a new one each time.

In the app (`features/agents/sites`) a browser gets its new tab at the press and the address afterwards, because it blocks a tab that opens later. The tab cannot reach the window of the app.
