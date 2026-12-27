import { confirm, SwitchRow, type OnInfo } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

import { useDesktopAction } from './use-desktop-action';

type DesktopSwitchProps = {
  readonly label: string;
  readonly hint?: string | undefined;
  readonly value: boolean;
  readonly change: (on: boolean) => Promise<void>;
  readonly offQuestion?: Omit<Parameters<typeof confirm>[0], 'destroys'> | undefined;
  readonly onInfo?: OnInfo;
};

export function DesktopSwitch({
  label,
  hint,
  value,
  change,
  offQuestion,
  onInfo,
}: DesktopSwitchProps) {
  const { busy, run } = useDesktopAction(label);
  const turn = async (on: boolean) => {
    if (!on && offQuestion && !(await confirm({ ...offQuestion, destroys: true }))) return;
    run(() => change(on));
  };
  return (
    <SwitchRow
      label={label}
      hint={hint}
      value={value}
      saving={busy}
      onInfo={onInfo}
      onChange={(on) => void turn(on)}
    />
  );
}

export function BelowSwitch({ children }: { readonly children: ReactNode }) {
  return (
    <YStack px="$4" pb="$3" gap="$2">
      {children}
    </YStack>
  );
}
