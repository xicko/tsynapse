# Vocabulary

One name for each thing. The app, the hub and its messages use plain words, because their reader may not be a developer. Code and documents use the usual technical terms.

## Things

| In the app | In code and documents | What it is |
| --- | --- | --- |
| hub | hub | the server of one person. It connects all devices and stores what they share |
| owner | owner | the person who runs the hub |
| tailnet | tailnet | a private Tailscale network: all devices that are logged in to one account |
| device | device | any phone, tablet or computer in the tailnet |
| computer | node | a computer on which `tsyn node` runs. The app never says "node" |
| what a computer offers, and what you allow | capability, trust | a function of a node that the hub may use, such as `terminal`, and the approval for it |
| agent | agent, `provider` | Claude Code or Codex at work. `provider` says which of the two |
| session | session | everything between you and one agent, from the first prompt on |
| conversation | conversation | what was said in a session. Also a session that tsynapse did not start, for example in a terminal. A chat is only between devices |
| turn | turn, `run` | the work of an agent from one message until it waits for the next one |
| request | `approval` | what an agent needs from you before it continues: a permission, an answer to a question, or the approval of a plan |
| instructions | instructions | the files `CLAUDE.md` and `AGENTS.md`, which an agent reads when it starts |
| note of Claude Code | agent note | what Claude Code wrote down for itself about a project. Its own documents call it auto memory |
| project | project | the sessions that work in one repository or folder |
| manager, worker | manager, crew | an agent that leads a project, and one that it started |
| helper | subagent | an agent inside of a session, started by the agent itself |
| goal | goal | what an agent works toward over many turns, until it is reached or you remove it |
| loop | loop | a prompt that repeats by itself in its session, until you stop it |
| entry, Left for you | `AgentTodo` | a question or a task that an agent leaves for you, in one list for all agents |
| artifact | artifact | a page, document, picture or file that an agent made for you |
| second opinion | opinion | another agent that reviews a plan, an answer or the changes, and only reads |
| handing over | hand-over | another agent continues the task when a usage limit is reached |
| usage limit | limit | how much of a subscription an agent has used |
| template | template | what the page for a new session is filled in with: the text, the folders, the agent and what it may do, under a name |
| allowance | allowance | how much one session may use before it stops, in tokens or in minutes of work. The owner sets it |
| job | job | something that the hub does at a time or when you press it: a reminder, a check, a command, a prompt. The page is called **Schedules** |
| cache of builds | build cache | files that a tool such as Go or Gradle keeps, so that the next build is faster. It belongs to the whole computer, and deleting it loses no work |
| build folder | build folder | a folder in a project that a tool makes and can make again, such as `node_modules` or `target` |
| tag | tag | a sticker with NFC that a phone reads. A tagged machine is something else: a device that joined Tailscale with a tag instead of the login of a person |
| panel | panel | the small window beside the tray icon of the desktop app |
| app lock | app lock | the app asks for your fingerprint, face or PIN before it opens |
| rule | rule | "when this happens, do that" |
| notification | notification | what an app on one of your devices shows, and tsynapse shows on the others |
| message | push message, note, prompt | a text that somebody sends: you in a chat or to an agent, or the hub to you |
| copied text | clip | a text or picture in the shared clipboard |

## Actions

| Word | Use it for | Not |
| --- | --- | --- |
| continue | work that was interrupted or waits | go on |
| turn on, turn off | a device, a switch | go on, go off |
| delete | something is destroyed | go, go away |
| remove | something leaves a list and still exists | take off |
| send | a message, a file, an answer | go out |
| allow, deny | a permission | let through |
| stop | a turn, a recording, a transfer | end, unless a program closes |
| check | find out whether something is right | look whether |
| log in | an account | sign in |

## States

| Word | What it says | Not |
| --- | --- | --- |
| online, offline | whether a device can be reached | away, gone |
| at home, away | where a person with a phone is | |
| deleted | it no longer exists | gone |
| free space | on a disk | room |
| usage left | of a usage limit | room |

A new word belongs into this table before it belongs into the app. The Mongolian of each word is in `apps/mobile/src/language/mn.po`.
