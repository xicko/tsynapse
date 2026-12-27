import { Group, Row } from '@tsynapse/ui';
import { useEffect, useEffectEvent, useState } from 'react';
import { Text } from 'tamagui';

import type { PanelChoices, PanelPart } from '@/desktop/desktop-shell';
import { globalKeysLabel, globalKeysOf } from '@/keyboard/global-keys';

import type { PanelShortcutProps } from './panel-shortcut';
import { useDesktopAction } from './use-desktop-action';

const how = 'Press the new keys, with Ctrl, Alt or Cmd. Backspace takes none, Esc keeps the old.';

const parts = [
  {
    part: 'now',
    title: 'Keys for the panel',
    what: 'They show what agents ask, who works and your devices on top of any app.',
    keysIn: ({ nowShortcut }: PanelChoices) => nowShortcut,
  },
  {
    part: 'copied',
    title: 'Keys for the copied texts',
    what: 'They show what you copied on top of any app.',
    keysIn: ({ shortcut }: PanelChoices) => shortcut,
  },
] as const;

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
  const [listening, setListening] = useState<PanelPart>();
  const { busy, run } = useDesktopAction('Not changed');

  const choose = (keys: string | null) => {
    const chosen = parts.find(({ part }) => part === listening);
    setListening(undefined);
    if (!chosen || keys === chosen.keysIn(state.panel)) return;
    run(() => shell.setPanelShortcut(chosen.part, keys));
  };

  useNextKeys(listening !== undefined, (event) => {
    event.preventDefault();
    event.stopPropagation();
    const keys = globalKeysOf(event);
    if (keys) choose(keys);
    else if (event.key === 'Backspace') choose(null);
    else if (event.key === 'Escape') setListening(undefined);
  });

  return (
    <Group>
      {parts.map(({ part, title, what, keysIn }) => {
        const listens = part === listening;
        const keys = keysIn(state.panel);
        const shown = keys === null ? 'None' : globalKeysLabel(keys);
        return (
          <Row
            key={part}
            title={title}
            detail={listens ? how : what}
            problem={listens ? undefined : (state.shortcutProblems[part] ?? undefined)}
            label={`${title}, ${listens ? how : shown}`}
            busy={busy}
            trailing={
              <Text fontSize="$3" color={listens ? '$textFaint' : '$textMuted'}>
                {listens ? '…' : shown}
              </Text>
            }
            onPress={() => setListening(listens ? undefined : part)}
          />
        );
      })}
    </Group>
  );
}
