import { Check, X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Button, Text, type ButtonProps } from 'tamagui';

type GroupProps = Omit<ButtonProps, 'children' | 'onPress'>;

type StatusRowProps = GroupProps & {
  readonly label: string;
  readonly on: boolean;
  readonly children: string;
  readonly onPress: () => void;
};

export function StatusRow({ label, on, children, onPress, ...group }: StatusRowProps) {
  return (
    <Button
      {...group}
      justify="flex-start"
      aria-label={`${label}: ${children}`}
      icon={on ? Check : X}
      onPress={onPress}
    >
      {children}
    </Button>
  );
}

type SwitchRowProps = GroupProps & {
  readonly label: string;
  readonly on: boolean;
  readonly onChange: (on: boolean) => void;
};

export function SwitchRow({ label, on, onChange, ...group }: SwitchRowProps) {
  return (
    <Button
      {...group}
      justify="flex-start"
      role="switch"
      aria-label={label}
      aria-checked={on}
      icon={on ? Check : X}
      onPress={() => onChange(!on)}
    >
      {label}
    </Button>
  );
}

export function Hint({ children }: { readonly children: ReactNode }) {
  return (
    <Text px="$2" pt="$2" fontSize="$2" color="$color11">
      {children}
    </Text>
  );
}
