# Pages, pictures and web pages that an agent shows

An agent can show an HTML page or a Markdown document instead of a long text, a picture, or a web page that it runs. The restrictions of each are described in [security.md](../security-of-agents.md#pages-of-an-agent).

## Pages

- **How they arrive:** the agent uses the tool `show_page`, or its answer names an HTML or Markdown file. The hub fetches that one when somebody opens it, gives it a star or saves it. The content lies on the disk of the hub like every attachment and goes with the output of the session.
- **Two addresses:** `GET /agent-pages/{pageId}/view` is a small page of the hub with one frame, and `…/document` is the page of the agent for that frame. It needs an address of its own, because its links to its own parts (`#second`) would leave a page that is written into the frame.
- **A page can offer a text.** The hub replaces `navigator.clipboard.writeText` inside the page, which the copy buttons of such pages call already. The app shows the text, and a press puts it into the message field.
- **A Markdown document is no page.** The app draws its text like an answer, without a web view. For an app from before, the locked view shows it as plain text.
- **HTML files in Files and in attachments** open in the same view (`features/page-view`, `server/internal/lockedpage`). Without the hub there is no locked view. The app then offers to open the copy on the phone in another app.

## Pictures

The tool `show_picture` takes a file from the folder of the session and a caption. The hub detects the type from the content. Every picture has the same height in the conversation, so that nothing moves when it loads.

## Artifacts

The tab Artifacts of a session lists its pages, documents, pictures and sent files, with a mark until somebody opened them on any device. The hub stores one row for each in `agent_artifacts`, with its position in the conversation but without its content.

- **What counts when an answer only names it:** an HTML or Markdown file that changed since the program of the session began, and that Git does not count as a file of a repository. Those belong to the changes. The computer decides this (`node/agent/named_files.go`), because only it sees the file.
- **A new version** has another checksum. It moves to the top and is to review again. The same file named once more changes nothing, and each way to write its name opens it.
- **What only a worker names** is for its manager and has no mark. What it shows with a tool has one.
- **Opened** means that the page, the document or the picture was on the screen. A press that failed leaves the mark, and so does an older version that the hub showed because the computer was away. In the chat a picture counts after a second.
- **The tab Artifacts of the page Agents** is the same list over all sessions. It begins with **To review**, only what nobody has opened, without archived sessions. When the last one is opened or marked, the reminder leaves the phones, too.
- **All and With a star** are other choices of this list, with the archive. A search looks in the titles and in the names of the files.
- **A star keeps one** when the output of its session goes, and its session keeps its line in the list after a year. A new version of the same file keeps the star. What an answer only names comes to the hub with the star, so it opens also after the file is gone. A file that was sent gets no star, because it belongs to "Files".
- **What a star keeps does not change any more** when the output of its session is gone. The hub then shows its copy and does not ask the computer, where another file can have the same name by now.
- **What ends it:** somebody takes the star away or deletes the session. The app says before both what goes.
- **"Save to Files" makes a copy** that belongs to nobody: it stays when the session, its output or the star goes, does not follow a new version, and can be sent to a device. So a star keeps a thing here with its chat, and Files keeps it for good or sends it on. The menu of a row, a selection, an open page and a picture have it. How the copy is made is in [files.md](files.md#what-an-agent-made).
- **How the lists stay right:** the event `agent.artifacts.updated` tells them that something came, was reviewed or got a star. News of the session alone does not load them again.
- **What the owner hears of it:** the message about a finished agent says what is new, such as "2 pages to review", and leads to the tab. When something waits for hours, one message without a sound counts everything that waits, only during the day of the owner. What it counted starts no other one (`agents/artifacts_told.go`).

## Web pages that an agent runs

An agent that builds a web page starts a server for it, such as `vite` on `localhost:5173`. The app shows the URL, and a press opens it in the browser of the current device.

- **What runs is found, not told:** a port on which a program of this session listens, and whose address was written in the session.
- **A door in the node** passes requests on to it, only for the device that asked. For the program the visitor comes from `localhost`. The door ends after 30 minutes without a request, 12 hours after somebody last opened it from the app, or with the session. A computer has only a few, and a new one closes the one that was unused longest.

Some things do not work through the proxy, because the browser uses plain `http` and another URL than the server expects:

- the camera, the microphone, the clipboard and service workers, which browsers only allow with `https` or on `localhost`,
- a script that calls another port directly, such as `http://localhost:3000/api`. The proxy of the development server (`server.proxy` in Vite) or a relative URL solves this,
- a cookie that a script of the page sets itself,
- a form of a page that sends no `Referer`,
- a server that only supports `https`, and one inside of a container with its own network,
- anything, if a firewall or an access rule of the tailnet blocks the dynamic ports of the computer.
