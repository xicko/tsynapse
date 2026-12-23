import { Badge, Row } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { Text } from 'tamagui';

type StatusRowProps = {
  readonly label: string;
  readonly on: boolean;
  readonly children: string;
  readonly onPress: () => void;
};

export function StatusRow({ label, on, children, onPress }: StatusRowProps) {
  return (
    <Row
      title={label}
      label={`${label}: ${children}`}
      trailing={<Badge tone={on ? 'success' : 'warning'}>{children}</Badge>}
      onPress={onPress}
    />
  );
}

export function Hint({ children }: { readonly children: ReactNode }) {
  return (
    <Text px="$4" fontSize="$2" color="$textMuted">
      {children}
    </Text>
  );
}
