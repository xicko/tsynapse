import { Group, SwitchRow } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

import { useDesktopAction } from './use-desktop-action';

type DesktopSwitchProps = {
  readonly label: string;
  readonly note?: string;
  readonly value: boolean;
  readonly change: (on: boolean) => Promise<void>;
  readonly children?: ReactNode;
};

export function DesktopSwitch({ label, note, value, change, children }: DesktopSwitchProps) {
  const { busy, run } = useDesktopAction(label);
  return (
    <YStack gap="$2">
      <Group>
        <SwitchRow
          label={label}
          hint={note}
          value={value}
          saving={busy}
          onChange={(on) => run(() => change(on))}
        />
      </Group>
      {children}
    </YStack>
  );
}
