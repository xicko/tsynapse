# Computers and nodes

What would hand a computer to somebody else, or end what runs on it, when somebody changed it by mistake. The link itself is in [node-link.md](../architecture/node-link.md) of the architecture.

## Who may do what

| Decision | Why |
| --- | --- |
| A trusted node is listed by device id, or by a name that is tied to the first device that links under it. The app allows only ids | A computer picks its own name, and can take one that is free again |
| Allowing a computer from the app needs no second factor that the hub checks. `TSYN_TRUST_FROM` narrows it down or turns it off | A key in the app would be registered over the same way that it protects, so it only helps after a login on the server. Every other device is notified at once |
| An action that must never come from an agent needs a signature from the hardware of the phone, and the computer checks it, not the hub | To the hub every program on a phone is its owner, also a shell over ADB. ECDSA on P-256, because the Keystore of Android has no Ed25519 with a fingerprint on every phone |
| A node links only to a device on its tailnet or to its own computer, also over https | Laptops roam. On another network the name of the hub can lead to a stranger, who could then use the shell, agents and ADB |
| A computer is removed from the list by a person, and the hub keeps its row | A node that is deleted automatically would lose what it was allowed after one day away. Without the row, a device could forget that it ran a node and then allow other computers |
| A computer that was installed anew gets its name, addresses and alerts back when it reports every network card of exactly one earlier computer that is offline, with the same system and owner, and that was not seen any more once the new one was there. It has to be allowed again, for agents too | The id is new, but the card is the same. A card of a dock moves between computers, so one of several is no proof, and neither is the only one of a computer that was there beside it. A report of a node is no reason to trust it |
| A node as a service reads a settings file that only its user can open, and nothing from the environment | Everybody can read a unit file, and a variable left in some profile could switch a capability on |
| Installing a node for another hub takes everything but `battery` away until it is named again. The code lists what stays, not what goes | The owner allowed it for one hub. In a list of what goes, `power` was forgotten |
| The desktop app asks for the hub only on the owner's own and tagged devices, and connects only after a press | Devices that others share have a hub that is not the owner's |

## What must not end

| Decision | Why |
| --- | --- |
| `tsyn install` turns lingering on before it talks to systemd | It creates the services of a user who has no login of its own, for example over `su`. Without it the installation ended there |
| Nodes are systemd user units with lingering, launchd agents and scheduled tasks. They run as the user | They need no password and no root. A Windows service would run as another account, without the files and the shell of the user |
| On Linux systemd stops only the node and leaves the rest to it (`KillMode=process`) | `tmux` that was started in a terminal belongs to the control group of the node, and each update ended it with everything inside |
| A capability that works goes off only after it failed twice, and agents never while one runs | The node ends the agents when `agent` goes off. An update that replaces `claude` for a second must not cost a session |
| Of two nodes on one computer the installed one works, and the one of the desktop app waits | Only the installed one runs without a login. If the first one stayed, the order of the login would decide what a computer may do |
| The desktop app tells the running node about a changed setting over its input, instead of starting it again | A new node ends every terminal and agent. The input belongs to the app alone, so there is no port that another program could write to |
| `tsyn install` without a person stops when it would end work, and does not wait | An agent that installs would wait for itself |

## The link

| Decision | Why |
| --- | --- |
| A request over the limit of a link is refused, not delayed, and the limit counts per method | Delaying it means to stop reading the link, which also stops answers and terminals, and two full sides would wait for each other |
| A frame has 10 seconds for each 32 KiB, and the link then stays for up to a minute while the other side is heard. It is tested with a request, not with a WebSocket ping | With 10 seconds for a whole frame, a slow line failed at the same batch forever. The library gives a ping 5 seconds, also behind a frame that may take 10 |
| Linux keeps at most 128 KiB unsent for the link (`TCP_NOTSENT_LOWAT`) | Its buffer grows to 4 MiB, and a writer that waits continues only when a third of that is free. A build of 50 MB ended the link of a line that moved the whole time |
| The hub sends a `heartbeat` event every 30 seconds, and a subscriber may be 1024 events behind | A page left open replaced its quiet socket each minute and read all lists again, 20,000 requests a day. With 64, deleting a group of 500 files cut every page off |
| How old something is comes from `internal/clock`, not from `time.Since` | That clock stands still while a computer sleeps. A text that was copied before the night went to the other devices as new in the morning |
| A node calls the hub from its own Tailscale address, and the hub also listens on IPv6 | Some VPNs take all IPv4 routes, also those of Tailscale. A browser cannot choose where its connection starts, but such a VPN often leaves IPv6 alone |
| A hub is told by the id in its database, never by its address | The same hub has a name, an IPv4 and an IPv6 address, and the owner may change it |

## The programs of a computer

| Decision | Why |
| --- | --- |
| The command that sets a computer up is typed into a terminal by the hub, and not started | It installs programs of others and asks for a password. The refusal of control characters is in one place that no app can pass by |
| The list has names in a separate form, not the text of a Brewfile or of `winget export` | A Brewfile is Ruby code, and both can hold an address with a login |
| Projects are cloned by the node with Git, and not by a command in a terminal | One approval counts for a list of projects, each one has its own result, and Git without questions cannot wait for a password that nobody types |
| MCP servers, `CLAUDE.md` and logins are not taken over from another computer | They can hold a key, and a program cannot tell in which line |
| A folder for agents or files that `tsyn install` was told is made only in the home folder | A folder elsewhere can be on a disk that is not there at the moment |
| Homebrew is read from its receipts, not with `brew bundle dump` or `brew list` | `brew` fetches lists from the internet, also with `HOMEBREW_NO_AUTO_UPDATE`, and on a Mac without the developer tools it can open their installer |
| A program from another tap gets `trusted: true` in the Brewfile | Homebrew refuses it otherwise since 6.0 |
| apt installs a list one program at a time | `apt-get install` with many names installs nothing when one of them is unknown (tried in Debian) |
