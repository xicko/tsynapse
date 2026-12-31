# Troubleshooting

| Problem | Solution |
| --- | --- |
| Port 8081 is taken when you [try it on one computer](../README.md#try-it-on-one-computer) | Accept the port that Expo offers, such as 8082. Then stop the hub with Ctrl+C and allow that page: `TSYN_ALLOWED_ORIGINS=http://localhost:8082 pnpm server:hub`. Without it, the page says that the hub did not answer |
| The [command that adds a computer](setup.md#3-a-computer) says that Tailscale is not logged in to the account of your hub | That computer is in another tailnet than the hub. Log in with the account of the hub |
| `systemd is off in this Linux under Windows` | Write `[boot]` and below it `systemd=true` into `/etc/wsl.conf`, run `wsl --shutdown` in PowerShell, and run the command again |
| `this Linux has no systemd that starts it` | `tsynapse` is installed, but nothing starts it, for example in a container. Let the program that starts your services run the command in that message as your own user |
| `needs Node.js … or newer` at an agent | Update Node.js on that computer, then open the list again |
| `the hub does not allow this login` in the app or a browser, or `the hub does not allow the Tailscale login of this computer` in `node.log` | The device is logged in to Tailscale with another account than the hub allows. Switch the account there, or add the login to `TSYN_ALLOWED_LOGINS`, see [step 2](setup.md#2-the-hub). A device with a tag needs `TSYN_ALLOWED_TAGS`, see [settings.md](settings.md#the-hub) |
| `Tailscale does not run`, `is not logged in` or `is turned off on this computer`, or `is not reached through Tailscale` | Connect Tailscale on that computer. The node retries automatically |
| The app or a browser does not reach the hub while another VPN is connected | That VPN also routes the IPv4 range of Tailscale. An app that was connected before switches to the IPv6 address of the hub, and **Settings > Hub** says so. For the first connection, or in a browser, use that address: `http://[<address>]:7420`. `tailscale ip -6 <hub>` prints it. `tsyn` bypasses such a VPN automatically |
| `another computer answers at the address of the hub` | You moved the hub to [a new server](backups.md#a-new-server) without its data. Run the [command that adds a computer](setup.md#3-a-computer) there again, with the same `--capabilities` and folders. In the desktop app, turn the capabilities off and on again. If you did not move the hub, somebody else uses its address |
| `No copy of the backups for 7 days` | Turn on the computer that keeps them. If it is on, `node.log` there has the reason, for example a full disk |
| A capability of a computer is not allowed yet | Press **Allow** in the app on your phone, or run `hub.sh trust`, see [step 3](setup.md#3-a-computer) |
| The hub is slow, sends no messages, or its disk is full | See **Settings > Hub** in the app, or run `~/tsynapse/hub.sh status`, which also shows the disk usage of Docker |
| The hub does not start | See `~/tsynapse/hub.sh logs` |
| You need a log from before the last update of the hub | `~/tsynapse/logs` has the last two compressed logs. The hub starts a new one with each update and each change of its settings. Read them with `zcat` or `zgrep` |
| No device reaches the hub any more, and `tailscale status` on its computer says that it is logged out | The key of that computer expired. Run `sudo tailscale up` there, and disable key expiry as in [step 2](setup.md#2-the-hub) |
| `Update failed` at a computer | The node keeps the old version and tries again after an hour, three times in total. To retry later, turn **Update by itself** off and on. `node.log` there has the details |
| The app on the phone does not update | **Settings > About** shows the reason. If it waits for the first phone of a staged update, open the app there, or press **Give it to all now** under **Settings > Hub**. `INSTALL_FAILED_…` is an error code of Android. After a failure the app retries within a day, or immediately with **Install now** |
| The desktop app rolled back to the old version | **Settings > About** shows the reason. It installs that version again only when you press **Install and start again** |
| A node does not connect | Read its log: `node.log` in `~/.config/tsynapse`, in `~/Library/Application Support/tsynapse` or in `%APPDATA%\tsynapse`. The node of the desktop app writes to `tsynapse.log` instead, on macOS in `~/Library/Logs/com.xicko.tsynapse.desktop` |
