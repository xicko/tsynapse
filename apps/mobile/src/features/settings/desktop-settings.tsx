import { t } from '@lingui/core/macro';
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
  title: t`Disconnect this computer?`,
  message: t`Every agent on this computer ends at once, and a terminal may end too.`,
  confirmLabel: t`Disconnect`,
  icon: 'disconnect',
} as const;

const terminalOff = {
  title: t`Turn off the shell on this computer?`,
  message: t`Every terminal on this computer ends at once, with what runs in it.`,
  confirmLabel: t`Turn off`,
  icon: 'power',
} as const;

const agentOff = {
  title: t`Turn off agents on this computer?`,
  message: t`Every agent on this computer ends at once.`,
  confirmLabel: t`Turn off`,
  icon: 'power',
} as const;

function OfThisComputer({ shell, state }: DesktopProps) {
  return (
    <>
      <DesktopSwitch
        label={t`Receive files`}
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
          label={t`Wake others`}
          icon="wake"
          hint={t`With a signal in its own network`}
          value={state.wake}
          change={shell.setWake}
        />
      )}
      {state.adb === undefined ? null : (
        <DesktopSwitch
          label={t`Control phones`}
          icon="adb"
          hint={t`Anyone on this hub can use those phones`}
          value={state.adb}
          change={shell.setAdb}
        />
      )}
      {state.power === undefined ? null : (
        <DesktopSwitch
          label={t`Sleep and shut down`}
          icon="power"
          hint={t`Also while somebody works here`}
          value={state.power}
          change={shell.setPower}
        />
      )}
      <DesktopSwitch
        label={t`Shell`}
        icon="shell"
        hint={t`Anyone on this hub can run any command`}
        value={state.terminal}
        change={shell.setTerminal}
        offQuestion={terminalOff}
      />
      <DesktopSwitch
        label={t`Agents`}
        icon="agents"
        hint={t`Agents work as you in the folders below`}
        value={state.agent}
        change={shell.setAgent}
        offQuestion={agentOff}
      />
      <BelowRow>
        <AgentFolders shell={shell} folders={state.agentFolders} />
      </BelowRow>
      {state.folders === undefined ? null : (
        <DesktopSwitch
          label={t`Sync folders`}
          icon="syncFolders"
          hint={t`Not a backup. Deletions sync too`}
          value={state.folders}
          change={shell.setFolders}
          onInfo={explains('folders')}
        />
      )}
      <DesktopSwitch
        label={t`Awake while working`}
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
    <Section label={t`What other devices may do here`} onInfo={explains('desktop')}>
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
        label={t`Connect to the hub`}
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
        label={t`Show notifications`}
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
        label={t`Share clipboard`}
        icon="clipboard"
        hint={t`A password of plain words goes along`}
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
          label={t`Paste when chosen`}
          icon="paste"
          hint={t`Into the program in front, no passwords`}
          value={state.paste}
          change={shell.setPaste}
        />
      ) : null}
      <DesktopSwitch
        label={t`Start at login`}
        icon="login"
        value={state.startAtLogin}
        change={shell.setStartAtLogin}
      />
      <DesktopSwitch
        label={t`Tray icon`}
        icon="systemBar"
        hint={state.tray ? undefined : t`Open the app again to see the window`}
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
