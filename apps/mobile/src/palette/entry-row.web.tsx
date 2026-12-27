import { t } from '@lingui/core/macro';
import { scale, Text } from '@tsynapse/ui';
import { useEffect } from 'react';
import { styled, XStack, YStack } from 'tamagui';

import type { Entry } from './entry';

const Option = styled(XStack, {
  role: 'option',
  items: 'center',
  gap: '$3',
  minH: '$8',
  px: '$3',
  py: '$1.5',
  rounded: '$3',
  cursor: 'pointer',
  variants: {
    chosen: { true: { bg: '$control' } },
    off: { true: { cursor: 'default' } },
  } as const,
});

const kindNames: Readonly<Record<Entry['kind'], string>> = {
  Page: t`Page`,
  Action: t`Action`,
  Device: t`Device`,
  Computer: t`Computer`,
  Project: t`Project`,
  Agent: t`Agent`,
  Terminal: t`Terminal`,
  Schedule: t`Schedule`,
  File: t`File`,
};

type EntryRowProps = {
  readonly entry: Entry;
  readonly optionId: string;
  readonly chosen: boolean;
  readonly saysKind: boolean;
  readonly onPoint: () => void;
  readonly onChoose: () => void;
};

const keepsTheField = {
  onMouseDown: (event: MouseEvent) => event.preventDefault(),
} as object;

export function EntryRow({ entry, optionId, chosen, saysKind, onPoint, onChoose }: EntryRowProps) {
  const { label, detail, blocked, icon: Icon, kind, keys } = entry;
  const off = blocked !== undefined;
  const second = blocked ?? detail;
  const hint = keys ?? (saysKind ? kindNames[kind] : undefined);

  useEffect(() => {
    if (chosen) document.getElementById(optionId)?.scrollIntoView({ block: 'nearest' });
  }, [chosen, optionId]);

  return (
    <Option
      id={optionId}
      aria-selected={chosen}
      aria-disabled={off}
      chosen={chosen}
      off={off}
      onPress={onChoose}
      {...keepsTheField}
      {...{ onMouseMove: onPoint }}
    >
      <Icon size={scale.icon.large} strokeWidth={scale.line.fine} color="$textMuted" />
      <YStack flex={1} minW={0}>
        <Text numberOfLines={1} fontSize="$3" color={off ? '$textMuted' : '$color'}>
          {label}
        </Text>
        {second ? (
          <Text numberOfLines={1} fontSize="$2" color="$textMuted">
            {second}
          </Text>
        ) : null}
      </YStack>
      {hint ? (
        <Text shrink={0} fontSize="$2" color="$textMuted">
          {hint}
        </Text>
      ) : null}
    </Option>
  );
}
