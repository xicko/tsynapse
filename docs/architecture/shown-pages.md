# Pages, pictures and web pages that an agent shows

An agent can show an HTML page instead of a long text, a picture, or a web page that it runs. What each of them may not do is in [security.md](../security-of-agents.md#pages-of-an-agent).

## Pages

- **How they arrive:** the agent uses the tool `show_page`, or its answer names an HTML file, which the hub then fetches from the computer. The content lies on the disk of the hub like every attachment and goes with the output of the session.
- **Two addresses:** `GET /agent-pages/{pageId}/view` is a small page of the hub with one frame, and `…/document` is the page of the agent for that frame. It needs an address of its own, because its links to its own parts (`#second`) would leave a page that is written into the frame.
- **A page can offer a text.** The hub replaces `navigator.clipboard.writeText` inside the page, which the copy buttons of such pages call already. The app shows the text, and a press puts it into the message field.
- **HTML files in Files and in attachments** open in the same view (`features/page-view`, `server/internal/lockedpage`). Without the hub there is no locked view. The app then offers to open the copy on the phone in another app.

## Pictures

The tool `show_picture` takes a file from the folder of the session and one line about it. The hub finds the type in the bytes. Every picture has the same height in the chat, so that nothing moves when it arrives.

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
