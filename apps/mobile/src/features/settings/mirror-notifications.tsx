import { SwitchRow } from '@tsynapse/ui';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

import { DesktopSwitch } from './desktop-switch';

type MirrorNotificationsProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

const label = "Send this computer's notifications";
const nothingToChange = () => undefined;

export function MirrorNotifications({ shell, state }: MirrorNotificationsProps) {
  if (state.system === 'macos') {
    return (
      <SwitchRow
        disabled
        label={label}
        icon="notifications"
        hint="Not possible on a Mac"
        value={false}
        onChange={nothingToChange}
      />
    );
  }
  return (
    <DesktopSwitch
      label={label}
      icon="notifications"
      hint="Also private messages and codes"
      value={state.mirror}
      change={shell.setMirror}
    />
  );
}
