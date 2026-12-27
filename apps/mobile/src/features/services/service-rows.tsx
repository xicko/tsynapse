import { Badge, Row, Text, type PictureName } from '@tsynapse/ui';
import type { ReactNode } from 'react';

type StatusRowProps = {
  readonly label: string;
  readonly icon: PictureName;
  readonly on: boolean;
  readonly optional?: boolean;
  readonly expanded?: boolean;
  readonly children: string;
  readonly onPress: () => void;
};

export function StatusRow({
  label,
  icon,
  on,
  optional = false,
  expanded,
  children,
  onPress,
}: StatusRowProps) {
  return (
    <Row
      title={label}
      icon={icon}
      label={`${label}: ${children}`}
      expanded={expanded}
      trailing={<Badge tone={on ? 'success' : optional ? 'neutral' : 'warning'}>{children}</Badge>}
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
