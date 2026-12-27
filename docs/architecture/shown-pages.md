# Pages, pictures and web pages that an agent shows

An agent can show an HTML page or a Markdown document instead of a long text, a picture, or a web page that it runs. The restrictions of each are described in [security.md](../security-of-agents.md#pages-of-an-agent).

## Pages

- **How they arrive:** the agent uses the tool `show_page`, or its answer mentions an HTML or Markdown file, which the hub then fetches from the computer. The content is stored on the disk of the hub like every attachment and is deleted with the output of the session.
- **Two URLs:** `GET /agent-pages/{pageId}/view` is a small page of the hub with an iframe, and `…/document` is the page of the agent inside of it. It needs its own URL, because links to its own sections (`#second`) would leave a page that is embedded with `srcdoc`.
- **A page can offer a text.** The hub replaces `navigator.clipboard.writeText` inside the page, which copy buttons usually call. The app shows the text, and a press puts it into the message field.
- **A Markdown document is not a page.** The app renders it like an answer, without a web view. For older apps the sandboxed view shows it as plain text.
- **HTML files in Files and in attachments** open in the same view (`features/page-view`, `server/internal/lockedpage`). The sandboxed view needs the hub. Without it the app offers to open the copy on the phone in another app.

## Pictures

The tool `show_picture` takes a file from the folder of the session and a caption. The hub detects the type from the content. Every picture has the same height in the conversation, so that nothing moves when it loads.

## Artifacts

The tab Artifacts of a session lists its pages, documents, pictures and sent files, with a mark until somebody opened them on any device. The hub stores one row for each in `agent_artifacts`, with its position in the conversation but without its content.

- **Files that an answer only mentions count** if they are HTML or Markdown files that changed since the program of the session started and that are not tracked by Git. Tracked files belong to the changes. The node decides this (`node/agent/named_files.go`), because only it can see the file.
- **A new version** has a different checksum. It moves to the top and has to be reviewed again. Mentioning the same file again changes nothing, and every notation of its path opens it.
- **A file that only a worker mentions** is meant for its manager and has no mark. A file that a worker shows with a tool has one.
- **Opened** means that the page, the document or the picture was visible. After a failed attempt the mark stays, and also if the hub showed an older version because the computer was offline. In the conversation a picture counts after a second.
- **The tab Artifacts of the page Agents** is the same list for all sessions. It starts with **To review**, which only contains unopened items and no archived sessions. When the last one is opened or marked, the reminder is removed from the phones, too.
- **All and With a star** are other filters of this list, including the archive. The search covers titles and file names, in the database and without an index. You can filter by one kind and one project. The list loads 50 rows at a time.
- **A star keeps an item.** The item stays when the output of its session is deleted, together with its page, document or picture, and its session stays in the list after a year. A new version of the same file keeps the star, and the hub stores the version that was opened last. A file that was only mentioned is copied to the hub with the star. If the computer cannot provide it then, the app says so, and the hub stores it when somebody opens it. After that it can also be opened when the file no longer exists. Sent files cannot have a star, because they belong to "Files".
- **A kept item no longer changes** after the output of its session was deleted. The hub then shows its copy and does not ask the computer, where another file can have the same name by now. A page that was shown without a file keeps its star when another one with the same title arrives.
- **How it is deleted:** after the star is removed, the item is deleted within an hour if the output of its session is already deleted. The app asks before that. Deleting the session also deletes items with a star, and the confirmation says so.
- **"Save to Files" creates an independent copy:** it stays when the session, its output or the star is deleted, does not follow new versions, and can be sent to a device. So a star keeps an item with its conversation, and Files keeps it permanently or sends it on. The menu of a row, a selection, an open page and a picture offer it. How the copy is created is described in [files.md](files.md#what-an-agent-made).
- **Updates:** the event `agent.artifacts.updated` says that an item was added, reviewed or got a star. Other events of the session do not reload the lists.
- **Messages to the owner:** the message about a finished agent contains what is new, such as "2 pages to review", and opens the tab. If something waits for four hours, one silent message counts all waiting items, between 9:00 and 21:00 in the time zone of the owner and at most once in four hours. The same items never cause a second message (`agents/artifacts_told.go`).

## Web pages that an agent runs

An agent that builds a web page starts a server for it, such as `vite` on `localhost:5173`. The app shows the URL, and a press opens it in the browser of the current device.

- **Servers are detected, not reported:** a port on which a process of this session listens, and whose URL appeared in the session.
- **A proxy in the node** forwards requests to it, only for the device that opened it. The server sees requests from `localhost`. The proxy ends after 30 minutes without a request, or with the session.

Some things do not work through the proxy, because the browser uses plain `http` and another URL than the server expects:

- the camera, the microphone, the clipboard and service workers, which browsers only allow with `https` or on `localhost`,
- a script that calls another port directly, such as `http://localhost:3000/api`. The proxy of the development server (`server.proxy` in Vite) or a relative URL solves this,
- a cookie that a script of the page sets itself,
- a form of a page that sends no `Referer`,
- a server that only supports `https`, and one inside of a container with its own network,
- anything, if a firewall or an access rule of the tailnet blocks the dynamic ports of the computer.
