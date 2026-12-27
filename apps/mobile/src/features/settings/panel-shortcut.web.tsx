import { t } from '@lingui/core/macro';
import { Row, Text } from '@tsynapse/ui';
import { useEffect, useEffectEvent, useState } from 'react';

import type { PanelChoices, PanelPart } from '@/desktop/desktop-shell';
import { globalKeysLabel, globalKeysOf } from '@/keyboard/global-keys';

import type { PanelShortcutProps } from './panel-shortcut';
import { useDesktopAction } from './use-desktop-action';

const how = t`Press the new keys, with Ctrl, Alt or Cmd. Backspace takes none, Esc keeps the old.`;

const parts = [
  {
    part: 'now',
    title: t`Open the panel`,
    icon: 'keys',
    keysIn: ({ nowShortcut }: PanelChoices) => nowShortcut,
  },
  {
    part: 'copied',
    title: t`Copied texts`,
    icon: 'copiedTexts',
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
  const { busy, run } = useDesktopAction(t`Not changed`);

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
    <>
      {parts.map(({ part, title, icon, keysIn }) => {
        const listens = part === listening;
        const keys = keysIn(state.panel);
        const shown = keys === null ? t`None` : globalKeysLabel(keys);
        const said = listens ? how : shown;
        return (
          <Row
            key={part}
            title={title}
            icon={icon}
            detail={listens ? how : undefined}
            problem={listens ? undefined : (state.shortcutProblems[part] ?? undefined)}
            label={`${title}, ${said}`}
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
    </>
  );
}
