import { t } from '@lingui/core/macro';
import {
  CirclePause,
  CirclePlay,
  Ellipsis,
  EyeOff,
  PanelTop,
  Settings,
  Trash2,
} from '@tamagui/lucide-icons';
import { Button, type MenuItem, showMenu, Text, TextPart } from '@tsynapse/ui';
import { XStack } from 'tamagui';

import type { DesktopShell, DesktopState } from '@/desktop/desktop-shell';
import { useDesktopAction } from '@/features/settings/use-desktop-action';

import { otherLabel } from './panel-keys';

type PanelFooterProps = {
  readonly shell: DesktopShell;
  readonly state: DesktopState;
  readonly pastes: boolean;
  readonly pins: boolean;
  readonly canClear: boolean;
  readonly onClear: () => void;
};

function Hint({ keys, does }: { readonly keys: string; readonly does: string }) {
  return (
    <Text fontSize="$2" color="$textMuted">
      <TextPart fontSize="$2" color="$color">
        {keys}
      </TextPart>
      {` ${does}`}
    </Text>
  );
}

export function PanelFooter({ shell, state, pastes, pins, canClear, onClear }: PanelFooterProps) {
  const { run } = useDesktopAction(t`Not changed`);
  const { clipboard, ignoresNextCopy } = state;
  const menu: readonly MenuItem[] = [
    {
      name: 'ignore',
      label: ignoresNextCopy ? t`Do not ignore the next copy` : t`Ignore the next copy`,
      icon: EyeOff,
      blocked: clipboard ? undefined : t`Paused on this computer`,
      run: () => run(() => shell.ignoreNextCopy(!ignoresNextCopy)),
    },
    {
      name: 'pause',
      label: clipboard ? t`Pause on this computer` : t`Continue sharing`,
      icon: clipboard ? CirclePause : CirclePlay,
      run: () => run(() => shell.setClipboard(!clipboard)),
    },
    {
      name: 'open',
      label: t`Open tsynapse`,
      icon: PanelTop,
      run: () => run(() => shell.openFromPanel('page copied')),
    },
    {
      name: 'settings',
      label: t`Settings`,
      icon: Settings,
      run: () => run(() => shell.openFromPanel('page settings')),
    },
    {
      name: 'clear',
      label: t`Clear…`,
      icon: Trash2,
      danger: true,
      blocked: canClear ? undefined : t`Nothing to clear`,
      run: onClear,
    },
  ];
  return (
    <XStack
      shrink={0}
      items="center"
      gap="$4"
      height="$true"
      pl="$4"
      pr="$1.5"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <Hint keys="↵" does={pastes ? t`Paste` : t`Copy`} />
      {pins ? <Hint keys={otherLabel('P')} does={t`Pin`} /> : null}
      <XStack flex={1} />
      <Button
        look="ghost"
        width="$7"
        height="$7"
        p={0}
        aria-label={t`More`}
        aria-haspopup="menu"
        icon={Ellipsis}
        onPress={(event) => showMenu(t`Clipboard`, menu, event)}
      />
    </XStack>
  );
}
