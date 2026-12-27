# Pages, pictures and web pages that an agent shows

An agent can show an HTML page or a Markdown document instead of a long text, a picture, or a web page that it runs. What each of them may not do is in [security.md](../security-of-agents.md#pages-of-an-agent).

## Pages

- **How they arrive:** the agent uses the tool `show_page`, or its answer names an HTML or Markdown file, which the hub then fetches from the computer. The content lies on the disk of the hub like every attachment and goes with the output of the session.
- **Two addresses:** `GET /agent-pages/{pageId}/view` is a small page of the hub with one frame, and `…/document` is the page of the agent for that frame. It needs an address of its own, because its links to its own parts (`#second`) would leave a page that is written into the frame.
- **A page can offer a text.** The hub replaces `navigator.clipboard.writeText` inside the page, which the copy buttons of such pages call already. The app shows the text, and a press puts it into the message field.
- **A Markdown document is no page.** The app draws its text like an answer, without a web view. For an app from before, the locked view shows it as plain text.
- **HTML files in Files and in attachments** open in the same view (`features/page-view`, `server/internal/lockedpage`). Without the hub there is no locked view. The app then offers to open the copy on the phone in another app.

## Pictures

The tool `show_picture` takes a file from the folder of the session and one line about it. The hub finds the type in the bytes. Every picture has the same height in the chat, so that nothing moves when it arrives.

## What an agent left

The tab Artifacts of a session lists its pages, documents, pictures and sent files, with a mark until somebody opened them on any device. The hub keeps one row for each in `agent_artifacts`, with its place in the chat and never its content.

- **What counts when an answer only names it:** an HTML or Markdown file that changed since the program of the session began, and that Git does not count as a file of a repository. Those belong to the changes. The computer decides this (`node/agent/named_files.go`), because only it sees the file.
- **A new version** has another checksum. It moves to the top and is to review again. The same file named once more changes nothing, and each way to write its name opens it.
- **What only a worker names** is for its manager and has no mark. What it shows with a tool has one.
- **Opened** means that the page, the document or the picture was on the screen. A press that failed leaves the mark, and so does an older version that the hub showed because the computer was away. In the chat a picture counts after a second.
- **The tab Artifacts of the page Agents** is the same list over all sessions. It begins with **To review**, only what nobody has opened, without archived sessions. When the last one is opened or marked, the reminder leaves the phones, too.
- **All and With a star** are other choices of this list, with the archive. A search looks in the titles and in the names of the files, in the database and without an index. A filter takes one kind and one project. The rows come 50 at a time.
- **A star keeps one.** It stays when the output of its session goes, together with its page, document or picture, and its session keeps its line in the list after a year. A new version of the same file keeps the star, and the hub holds the version that was opened last. What an answer only names comes to the hub with the star. When the computer does not give it then, the app says so, and the hub gets it when somebody opens it. Once it is there, it opens also after the file is gone. A file that was sent gets no star, because it belongs to "Files".
- **What a star keeps does not change any more** when the output of its session is gone. The hub then shows its copy and does not ask the computer, where another file can have the same name by now. A page that was shown without a file keeps its own star when another one with the same title comes.
- **What takes it away:** the star is taken away, then it goes with the next clearing, within an hour, if the output of its session is gone. The app asks before that. Or somebody deletes the session, and the question before says that what has a star goes too.
- **"Save to Files" makes a copy** that belongs to nobody: it stays when the session, its output or the star goes, does not follow a new version, and can be sent to a device. So a star keeps a thing here with its chat, and Files keeps it for good or sends it on. The menu of a row, a selection, an open page and a picture have it. How the copy is made is in [files.md](files.md#what-an-agent-made).
- **How the lists stay right:** the event `agent.artifacts.updated` tells them that something came, was reviewed or got a star. News of the session alone does not load them again.
- **What the owner hears of it:** the message about a finished agent says what is new, such as "2 pages to review", and leads to the tab. When something waits for four hours, one message without a sound counts everything that waits, between 9 and 21 o'clock in the time zone of the owner and at most once in four hours. What it counted starts no other one (`agents/artifacts_told.go`).

## Web pages that an agent runs

An agent that builds a web page starts a server for it, such as `vite` on `localhost:5173`. The app names the address, and a press opens it in the browser of the device that somebody holds.

- **What runs is found, not told:** a port on which a program of this session listens, and whose address was written in the session.
- **A door in the node** passes requests on to it, only for the device that asked. For the program the visitor comes from `localhost`. The door ends after 30 minutes without a request, or with the session.

What does not work through a door, because the browser sees plain `http` and another address than the program expects:

- the camera, the microphone, the clipboard and service workers, which browsers allow only with `https` or on `localhost`,
- a script that calls another port by its name, such as `http://localhost:3000/api`. The proxy of the development server (`server.proxy` in Vite) or a relative address solves this,
- a cookie that a script of the page writes itself,
- a form of a page that sends no `Referer` at all,
- a server that speaks only `https`, and one inside a container with a network of its own,
- anything, when a firewall or an access rule of the tailnet closes the free ports of the computer.
