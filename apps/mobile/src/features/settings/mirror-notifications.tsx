import { Section } from '@tsynapse/ui';
import { Text } from 'tamagui';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';

import { DesktopSwitch } from './desktop-switch';

type MirrorNotificationsProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
};

const label = "Send this computer's notifications";
const note =
  'Shows them on your other devices. Everyone who can use this hub can read them, also private messages and one-time codes. The block rules count here too. Changing the hub turns it off.';
const macNote =
  'Not possible on a Mac. macOS does not let any app read the notifications of other apps, so your other devices cannot show them.';

export function MirrorNotifications({ shell, state }: MirrorNotificationsProps) {
  if (state.system === 'macos') {
    return (
      <Section label={label}>
        <Text fontSize="$2" color="$textMuted">
          {macNote}
        </Text>
      </Section>
    );
  }
  return state.node ? (
    <DesktopSwitch label={label} note={note} value={state.mirror} change={shell.setMirror} />
  ) : null;
}
