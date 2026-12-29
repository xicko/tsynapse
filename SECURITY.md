# Security

tsynapse can run commands on phones and computers, so a mistake here can be serious. Thank you for looking.

**Report vulnerabilities privately:** open the tab **Security** of this repository and choose **Report a vulnerability**. If you do not see that button, open an issue that only asks for a private way to report, without any detail. Please do not describe a vulnerability in an issue.

Describe the affected component, the required access (a device in the tailnet, an allowed login, none), the steps to reproduce, and the version from **Settings > About**. Do not include real names, addresses or keys. This project has one maintainer, so an answer can take a few days.

**Only the newest `main` receives fixes.** The owner of a hub builds a release from it and installs it, see [updates.md](docs/updates.md). Nodes and apps then update from the hub, unless this is turned off or the system asks for a confirmation.

The threat model is in [docs/security.md](docs/security.md), and for coding agents in [docs/security-of-agents.md](docs/security-of-agents.md). Please do not report the known limitations listed there, for example that everyone in `TSYN_ALLOWED_LOGINS` has full access.
