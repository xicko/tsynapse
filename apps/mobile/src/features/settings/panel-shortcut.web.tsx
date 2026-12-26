import { Group, Row } from '@tsynapse/ui';
import { useEffect, useEffectEvent, useState } from 'react';
import { Text } from 'tamagui';

import { globalKeysLabel, globalKeysOf } from '@/keyboard/global-keys';

import type { PanelShortcutProps } from './panel-shortcut';
import { useDesktopAction } from './use-desktop-action';

const how = 'Press the new keys, with Ctrl, Alt or Cmd. Backspace takes none, Esc keeps the old.';
const what = 'They show what you copied on top of any app.';

function useNextKeys(isOn: boolean, onKeys: (event: KeyboardEvent) => void): void {
  const press = useEffectEvent(onKeys);
  useEffect(() => {
    if (!isOn) return;
    const onKeyDown = (event: KeyboardEvent) => press(event);
    window.addEventListener('keydown', onKeyDown, { capture: true });
    return () => window.removeEventListener('keydown', onKeyDown, { capture: true });
  }, [isOn]);
}

export function PanelShortcut({ shell, state }: PanelShortcutProps) {
  const { shortcut } = state.panel;
  const [listens, setListens] = useState(false);
  const { busy, run } = useDesktopAction('Not changed');

  const choose = (keys: string | null) => {
    setListens(false);
    if (keys !== shortcut) run(() => shell.setPanelShortcut(keys));
  };

  useNextKeys(listens, (event) => {
    event.preventDefault();
    event.stopPropagation();
    const keys = globalKeysOf(event);
    if (keys) choose(keys);
    else if (event.key === 'Backspace') choose(null);
    else if (event.key === 'Escape') setListens(false);
  });

  const shown = shortcut === null ? 'None' : globalKeysLabel(shortcut);
  return (
    <Group>
      <Row
        title="Keys for the clipboard panel"
        detail={listens ? how : what}
        problem={listens ? undefined : (state.shortcutProblem ?? undefined)}
        label={`Keys for the clipboard panel, ${listens ? how : shown}`}
        busy={busy}
        trailing={
          <Text fontSize="$3" color={listens ? '$textFaint' : '$textMuted'}>
            {listens ? '…' : shown}
          </Text>
        }
        onPress={() => setListens(!listens)}
      />
    </Group>
  );
}
