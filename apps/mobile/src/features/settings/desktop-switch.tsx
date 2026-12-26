import { confirm, Group, SwitchRow } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

import { useDesktopAction } from './use-desktop-action';

type DesktopSwitchProps = {
  readonly label: string;
  readonly note?: string;
  readonly value: boolean;
  readonly change: (on: boolean) => Promise<void>;
  readonly offQuestion?: Omit<Parameters<typeof confirm>[0], 'destroys'> | undefined;
  readonly children?: ReactNode;
};

export function DesktopSwitch({
  label,
  note,
  value,
  change,
  offQuestion,
  children,
}: DesktopSwitchProps) {
  const { busy, run } = useDesktopAction(label);
  const turn = async (on: boolean) => {
    if (!on && offQuestion && !(await confirm({ ...offQuestion, destroys: true }))) return;
    run(() => change(on));
  };
  return (
    <YStack gap="$2">
      <Group>
        <SwitchRow
          label={label}
          hint={note}
          value={value}
          saving={busy}
          onChange={(on) => void turn(on)}
        />
      </Group>
      {children}
    </YStack>
  );
}
