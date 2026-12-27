import { BelowRow, Group, Section } from '@tsynapse/ui';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { explains } from '@/explained/explained-sheet';
import { ClipboardProblem } from '@/features/clipboard/clipboard-problem';

import { AgentFolders } from './agent-folders';
import { ConnectedElsewhere } from './connected-elsewhere';
import { DesktopSwitch } from './desktop-switch';
import { DesktopVersion } from './desktop-update';
import { MirrorNotifications } from './mirror-notifications';
import { hasProblem, NodeStatusText, StatusText } from './node-status';
import { PanelShortcut } from './panel-shortcut';
import { ReceiveFolder } from './receive-folder';

type DesktopProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

const nodeOff = {
  title: 'Disconnect this computer?',
  message: 'Every agent on this computer ends at once, and a terminal may end too.',
  confirmLabel: 'Disconnect',
  icon: 'disconnect',
} as const;

const terminalOff = {
  title: 'Turn off the shell on this computer?',
  message: 'Every terminal on this computer ends at once, with what runs in it.',
  confirmLabel: 'Turn off',
  icon: 'power',
} as const;

const agentOff = {
  title: 'Turn off agents on this computer?',
  message: 'Every agent on this computer ends at once.',
  confirmLabel: 'Turn off',
  icon: 'power',
} as const;

function OfThisComputer({ shell, state }: DesktopProps) {
  return (
    <>
      <DesktopSwitch
        label="Receive files on this computer"
        icon="receive"
        value={state.receiveFolder !== null}
        change={shell.setReceive}
      />
      {state.receiveFolder ? (
        <BelowRow>
          <ReceiveFolder shell={shell} folder={state.receiveFolder} />
        </BelowRow>
      ) : null}
      {state.wake === undefined ? null : (
        <DesktopSwitch
          label="Wake others through this computer"
          value={state.wake}
          change={shell.setWake}
        />
      )}
      {state.adb === undefined ? null : (
        <DesktopSwitch
          label="Control phones through this computer"
          hint="Anyone on this hub can use those phones"
          value={state.adb}
          change={shell.setAdb}
        />
      )}
      {state.power === undefined ? null : (
        <DesktopSwitch
          label="Sleep and shut down from other devices"
          icon="power"
          hint="Also while somebody works here"
          value={state.power}
          change={shell.setPower}
        />
      )}
      <DesktopSwitch
        label="Shell on this computer"
        icon="shell"
        hint="Anyone on this hub can run any command"
        value={state.terminal}
        change={shell.setTerminal}
        offQuestion={terminalOff}
      />
      <DesktopSwitch
        label="Agents on this computer"
        icon="agents"
        hint="Agents work as you in the folders below"
        value={state.agent}
        change={shell.setAgent}
        offQuestion={agentOff}
      />
      <BelowRow>
        <AgentFolders shell={shell} folders={state.agentFolders} />
      </BelowRow>
      {state.folders === undefined ? null : (
        <DesktopSwitch
          label="Sync folders"
          icon="syncFolders"
          hint="Not a backup. Deletions sync too"
          value={state.folders}
          change={shell.setFolders}
          onInfo={explains('folders')}
        />
      )}
      <DesktopSwitch
        label="Stay awake while working"
        icon="stayAwake"
        value={state.stayAwake}
        change={shell.setStayAwake}
      />
    </>
  );
}

function RemoteAccess({ shell, state }: DesktopProps) {
  const isElsewhere = state.nodeReport.status.state === 'elsewhere';
  if (!state.node || (isElsewhere && state.system !== 'windows')) return null;
  return (
    <Section label="What other devices may do here" onInfo={explains('desktop')}>
      <Group>
        {isElsewhere ? null : <OfThisComputer shell={shell} state={state} />}
        <MirrorNotifications shell={shell} state={state} />
      </Group>
    </Section>
  );
}

function Connection({ shell, state }: DesktopProps) {
  const isElsewhere = state.node && state.nodeReport.status.state === 'elsewhere';
  return (
    <Group>
      <DesktopSwitch
        label="Connect this computer to the hub"
        icon="connect"
        value={state.node}
        change={shell.setNode}
        offQuestion={isElsewhere ? undefined : nodeOff}
      />
      <BelowRow>
        <NodeStatusText report={state.nodeReport} />
        {isElsewhere ? (
          <ConnectedElsewhere appReadsNotifications={state.system === 'windows'} />
        ) : null}
      </BelowRow>
    </Group>
  );
}

function ThisApp({ shell, state }: DesktopProps) {
  return (
    <Group>
      <DesktopSwitch
        label="Show notifications on this computer"
        icon="notifications"
        value={state.notifications}
        change={shell.setNotifications}
      />
      {hasProblem(state.newsStatus) ? (
        <BelowRow>
          <StatusText status={state.newsStatus} />
        </BelowRow>
      ) : null}
      <DesktopSwitch
        label="Share the clipboard of this computer"
        icon="clipboard"
        hint="A password of plain words goes along"
        value={state.clipboard}
        change={shell.setClipboard}
        onInfo={explains('copied')}
      />
      {state.clipboardProblem ? (
        <BelowRow>
          <ClipboardProblem />
        </BelowRow>
      ) : null}
      <PanelShortcut shell={shell} state={state} />
      {state.canPaste ? (
        <DesktopSwitch
          label="Paste a chosen text at once"
          hint="Into the program in front, no passwords"
          value={state.paste}
          change={shell.setPaste}
        />
      ) : null}
      <DesktopSwitch
        label="Start at login"
        icon="login"
        value={state.startAtLogin}
        change={shell.setStartAtLogin}
      />
      <DesktopSwitch
        label="Tray icon"
        icon="systemBar"
        hint={state.tray ? undefined : 'Open the app again to see the window'}
        value={state.tray}
        change={shell.setTray}
      />
    </Group>
  );
}

function ShellSettings(props: DesktopProps) {
  return (
    <>
      <Connection {...props} />
      <RemoteAccess {...props} />
      <ThisApp {...props} />
      <DesktopVersion {...props} />
    </>
  );
}

export function DesktopSettings() {
  const state = useDesktopStore((store) => store.state);
  const shell = findShell();
  return shell && state ? <ShellSettings shell={shell} state={state} /> : null;
}
