# Security

The hub can run commands on phones and computers. Treat every route as remote code execution until shown otherwise.

## Who may call

- The hub listens on its Tailscale address, or on loopback in development. Never on `0.0.0.0`.
- Every request and socket is resolved with Tailscale `WhoIs` on the peer address. Forwarding headers are ignored.
- The caller's login must be in `TSYN_ALLOWED_LOGINS`. Tagged machines must be listed in `TSYN_ALLOWED_TAGS`.
- Routes that report a device's own state (battery, notifications, push tokens) accept only that device.
- A request body has at most 15 seconds to arrive, also when the hub refuses the caller or the route takes no body. After the answer is ready the rest has 5 seconds, then the connection closes. Uploads set their own pace, and a call may run for as long as it needs once its body has arrived.

## Browsers

- A request with an `Origin` header is refused unless the origin is the hub itself or is listed in `TSYN_ALLOWED_ORIGINS`. This applies to WebSockets too, so a page open in a tailnet browser cannot drive the hub.
- The `Host` header must match the hub, which stops DNS rebinding.

## Commands

- Commands are argument arrays. Nothing is joined into a shell string.
- A node runs only the capabilities enabled in its own config. `terminal` and `agent` are off by default.
- A terminal belongs to the login that opened it. Another login gets 404, and a tagged machine, which has no login, gets 403. The audit log records opening and closing, never what was typed or shown. It names the device that closed a terminal. A terminal that ended by itself, was left alone, or was lost with its node or the hub has no such device, so `system` closed it.
- Closing a terminal ends every process in its session, also those started with `nohup`. A shell never sees the node's `TSYN_` settings.
- A PIN or password is passed to the process that needs it, is never logged, never stored and never published.
- ADB commands come from an allowlist of subcommands that act on the device. The hub and the node both check it, because subcommands such as `pull`, `reverse` or `wait-for-device kill-server` would reach the node itself.
- A PIN and typed text travel to `adb shell` through standard input and the device reads them as data. A rejected PIN is not repeated in the error.
- Unlocking checks before the swipe, before the PIN and before Enter that the lock screen is in front. It stops when the phone does not confirm that, so the PIN does not end up in an app.
- The hub believes a node about which phones it reaches. Any computer that may link can announce `adb`, so it can receive a PIN or typed text meant for a phone. Allow only logins and tags you trust with that.
- The audit log names the ADB subcommand, never its arguments.

## Requests the hub makes

- A health check only uses http and https, follows at most three redirects, ignores proxy settings, gives up after 10 seconds and never reads the body.
- The address is checked when it is dialled, after the name is resolved and again for every redirect. Loopback, link-local, multicast and cloud metadata addresses are refused, and so are Tailscale's service addresses, which end on the hub's own computer.
- An IPv4 address inside an IPv6 one is checked as well: mapped, compatible, NAT64, 6to4 and Tailscale's 4via6. The local NAT64 range `64:ff9b:1::/48` is refused as a whole, because its layout differs per network.
- A check reports the status code or one of the hub's own phrases. Text from the other side is never stored or pushed.
- A redirect target is not told which address the check started from.
- At most 20 checks run at the same time.

## Data

- Secrets come from the environment. `gitleaks` runs in CI.
- The audit log keeps each action, its target, its outcome and who asked for it for 180 days. That is a login, the tags of a tagged machine, or `system` when the hub acted by itself.
- A push message for a note carries at most 200 characters of it, which FCM and ntfy can read.
- An error from `core.Push` never contains the title or body of the message, because the sender logs it.
- Mirrored notifications expire after `TSYN_NOTIFICATION_RETENTION`.
- A push token is never logged and never returned by the API, also not in the error for a refused request.
- A device that deleted its push token or left the tailnet gets no push messages, also none that were already waiting.
- Push messages pass through Google and the ntfy server, which can read them. Use an ntfy topic that only you can read.
- Uploads are hashed while they stream. A mismatch deletes the file.
- File names from clients are labels only. Paths on disk are generated.
- Files are served only as attachments of type `application/octet-stream` with `nosniff`, whatever type the uploader claimed.

## Reporting

This is a private repository. Open an issue with the `security` label.
