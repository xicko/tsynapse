import { ChevronRight, type X } from '@tamagui/lucide-icons';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { Spinner, styled, Text, XStack, YStack } from 'tamagui';

import { ToggleTrack } from './toggle';

const RowFrame = styled(XStack, {
  tag: 'button',
  items: 'center',
  gap: '$3',
  minH: 52,
  width: '100%',
  px: '$4',
  py: '$2.5',
  borderWidth: 0,
  borderTopWidth: 1,
  borderColor: '$borderColor',
  bg: '$surface',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: {
    outlineColor: '$outlineColor',
    outlineStyle: 'solid',
    outlineWidth: 2,
    outlineOffset: -2,
  },
});

const reachable = Platform.OS === 'web' ? {} : { accessible: true };
const unavailable = 0.45;

export function Group({ children }: { readonly children: ReactNode }) {
  return (
    <YStack bg="$surface" borderWidth={1} borderColor="$borderColor" rounded="$5" overflow="hidden">
      <YStack mt={-1}>{children}</YStack>
    </YStack>
  );
}

type RowTextProps = {
  readonly title: string;
  readonly detail?: string | undefined;
  readonly danger?: boolean;
};

function RowText({ title, detail, danger = false }: RowTextProps) {
  return (
    <YStack flex={1} minW={0} gap="$0.5">
      <Text text="left" fontSize="$3" fontWeight="500" color={danger ? '$dangerText' : '$color'}>
        {title}
      </Text>
      {detail ? (
        <Text text="left" fontSize="$2" color="$textMuted">
          {detail}
        </Text>
      ) : null}
    </YStack>
  );
}

type RowProps = RowTextProps & {
  readonly label?: string | undefined;
  readonly icon?: typeof X | undefined;
  readonly trailing?: ReactNode;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onPress: () => void;
};

export function Row({
  title,
  detail,
  danger = false,
  label,
  icon: Icon,
  trailing = <ChevronRight size={18} color="$textFaint" />,
  busy = false,
  disabled = false,
  onPress,
}: RowProps) {
  const off = busy || disabled;
  return (
    <RowFrame
      {...reachable}
      role="button"
      aria-label={label ?? [title, detail].filter(Boolean).join(', ')}
      aria-disabled={off}
      aria-busy={busy}
      disabled={off}
      opacity={disabled ? unavailable : 1}
      onPress={off ? undefined : onPress}
    >
      {Icon ? <Icon size={20} color={danger ? '$dangerText' : '$textMuted'} /> : null}
      <RowText title={title} detail={detail} danger={danger} />
      {busy ? <Spinner size="small" color="$textMuted" /> : trailing}
    </RowFrame>
  );
}

type SwitchRowProps = {
  readonly label: string;
  readonly hint?: string | undefined;
  readonly value: boolean | undefined;
  readonly saving?: boolean;
  readonly disabled?: boolean;
  readonly onChange: (value: boolean) => void;
};

export function SwitchRow({
  label,
  hint,
  value,
  saving = false,
  disabled = false,
  onChange,
}: SwitchRowProps) {
  const off = disabled || value === undefined;
  return (
    <RowFrame
      {...reachable}
      role="switch"
      aria-label={label}
      aria-checked={value ?? false}
      aria-disabled={off}
      aria-busy={saving}
      disabled={off}
      opacity={off ? unavailable : 1}
      onPress={off ? undefined : () => onChange(!value)}
    >
      <RowText title={label} detail={value === undefined ? 'No data' : hint} />
      {saving ? <Spinner size="small" color="$textMuted" /> : null}
      <ToggleTrack on={value ?? false} />
    </RowFrame>
  );
}
