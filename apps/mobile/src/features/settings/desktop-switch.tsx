import { Section } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Text } from 'tamagui';

import { SwitchRow } from './switch-row';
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
    <Section label={label}>
      <SwitchRow
        label={label}
        value={value}
        saving={busy}
        onChange={(on) => run(() => change(on))}
      />
      {note ? (
        <Text fontSize="$2" color="$color10">
          {note}
        </Text>
      ) : null}
      {children}
    </Section>
  );
}
