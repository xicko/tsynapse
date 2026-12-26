import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { ClipboardProblem } from '@/features/clipboard/clipboard-problem';

import { AgentFolders } from './agent-folders';
import { ConnectedElsewhere } from './connected-elsewhere';
import { DesktopSwitch } from './desktop-switch';
import { DesktopVersion } from './desktop-update';
import { MirrorNotifications } from './mirror-notifications';
import { NewsProblem, NodeStatusText } from './node-status';
import { PanelShortcut } from './panel-shortcut';
import { ReceiveFolder } from './receive-folder';

type DesktopProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

const terminalNote =
  'Lets everyone who can use this hub open a shell on this computer and run any command as you, also while nobody sits here. Changing the hub turns it off.';
const agentNote =
  'Lets everyone who can use this hub start coding agents here. An agent works as you in the folders below: it can read and change their files and run commands. Changing the hub turns it off.';

const receiveNote =
  'Your other devices can send files straight into a folder that you choose. A file never replaces another one. Changing the hub turns it off.';

const clipboardNote =
  'What you copy here goes to your other devices, and what you copy there comes here. It begins when "Share what I copy" is on under Copied. What a password manager marks, and what looks like a password or a code, stays here.';

const foldersNote =
  'Your other devices can choose folders in your home folder. Their files stay the same on the computers that hold them. This is not a backup: a deletion on one computer deletes the file on all of them. Changing the hub turns it off.';

const stayAwakeNote =
  'Keeps this computer from falling asleep while an agent works, a terminal is in use or a file arrives. On battery it does so only above 20%. With a closed lid it sleeps anyway.';

const powerNote =
  'Your other devices can put this computer to sleep, shut it down, restart it or lock it, also while somebody works here.';

const nodeOff = {
  title: 'Disconnect this computer?',
  message: 'Every agent on this computer ends at once, and a terminal may end too.',
  confirmLabel: 'Disconnect',
};

const terminalOff = {
  title: 'Turn off the shell on this computer?',
  message: 'Every terminal on this computer ends at once, with what runs in it.',
  confirmLabel: 'Turn off',
};

const agentOff = {
  title: 'Turn off agents on this computer?',
  message: 'Every agent on this computer ends at once.',
  confirmLabel: 'Turn off',
};

function RemoteAccess({ shell, state }: DesktopProps) {
  return (
    <>
      <DesktopSwitch
        label="Receive files on this computer"
        note={receiveNote}
        value={state.receiveFolder !== null}
        change={shell.setReceive}
      >
        {state.receiveFolder ? <ReceiveFolder shell={shell} folder={state.receiveFolder} /> : null}
      </DesktopSwitch>
      {state.power === undefined ? null : (
        <DesktopSwitch
          label="Sleep and shut down from other devices"
          note={powerNote}
          value={state.power}
          change={shell.setPower}
        />
      )}
      <DesktopSwitch
        label="Shell on this computer"
        note={terminalNote}
        value={state.terminal}
        change={shell.setTerminal}
        offQuestion={terminalOff}
      />
      <DesktopSwitch
        label="Agents on this computer"
        note={agentNote}
        value={state.agent}
        change={shell.setAgent}
        offQuestion={agentOff}
      >
        <AgentFolders shell={shell} folders={state.agentFolders} />
      </DesktopSwitch>
      {state.folders === undefined ? null : (
        <DesktopSwitch
          label="Sync folders"
          note={foldersNote}
          value={state.folders}
          change={shell.setFolders}
        />
      )}
      <DesktopSwitch
        label="Stay awake while working"
        note={stayAwakeNote}
        value={state.stayAwake}
        change={shell.setStayAwake}
      />
    </>
  );
}

function ShellSettings({ shell, state }: DesktopProps) {
  const isElsewhere = state.node && state.nodeReport.status.state === 'elsewhere';
  const appReadsNotifications = !isElsewhere || state.system === 'windows';
  return (
    <>
      <DesktopSwitch
        label="Connect this computer to the hub"
        value={state.node}
        change={shell.setNode}
        offQuestion={isElsewhere ? undefined : nodeOff}
      >
        <NodeStatusText report={state.nodeReport} />
      </DesktopSwitch>
      {isElsewhere ? <ConnectedElsewhere appReadsNotifications={appReadsNotifications} /> : null}
      {state.node && !isElsewhere ? <RemoteAccess shell={shell} state={state} /> : null}
      {appReadsNotifications ? <MirrorNotifications shell={shell} state={state} /> : null}
      <DesktopSwitch
        label="Notifications on this computer"
        note="Shows messages from your other devices, except for what this window shows already."
        value={state.notifications}
        change={shell.setNotifications}
      >
        <NewsProblem status={state.newsStatus} />
      </DesktopSwitch>
      <DesktopSwitch
        label="Share the clipboard of this computer"
        note={clipboardNote}
        value={state.clipboard}
        change={shell.setClipboard}
      >
        <ClipboardProblem />
      </DesktopSwitch>
      <PanelShortcut shell={shell} state={state} />
      <DesktopSwitch
        label="Start at login"
        note="Starts in the background, without a window."
        value={state.startAtLogin}
        change={shell.setStartAtLogin}
      />
      <DesktopSwitch
        label="Tray icon"
        note="Without the icon, open the app again to bring the window back."
        value={state.tray}
        change={shell.setTray}
      />
      <DesktopVersion shell={shell} state={state} />
    </>
  );
}

export function DesktopSettings() {
  const state = useDesktopStore((store) => store.state);
  const shell = findShell();
  return shell && state ? <ShellSettings shell={shell} state={state} /> : null;
}
