import { Check } from '@tamagui/lucide-icons';
import { useEffect } from 'react';
import { Platform } from 'react-native';
import { styled, View, XStack, YStack } from 'tamagui';

import { reachable } from '../../components/pressable';
import { Text } from '../../components/text';
import { scale } from '../../theme/scale';

import type { Listed } from './listed';

const Line = styled(XStack, {
  items: 'center',
  gap: '$3',
  minH: '$8',
  px: '$3',
  py: '$2',
  rounded: '$3',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  variants: { pointedAt: { true: { bg: '$control', hoverStyle: { bg: '$control' } } } } as const,
});

type ListedLineProps = {
  readonly entry: Listed;
  readonly id: string;
  readonly place: number;
  readonly count: number;
  readonly several: boolean;
  readonly chosen: boolean;
  readonly pointedAt: boolean;
  readonly onChoose: (value: string) => void;
};

type Said = Pick<ListedLineProps, 'id' | 'place' | 'count' | 'several' | 'chosen'>;

const keepsTheCaret = (event: MouseEvent) => event.preventDefault();

function saidOf({ id, place, count, several, chosen }: Said): object {
  if (Platform.OS !== 'web') {
    return { ...reachable, role: several ? 'checkbox' : 'radio', 'aria-checked': chosen };
  }
  return {
    id,
    role: 'option',
    'aria-selected': chosen,
    'aria-posinset': place + 1,
    'aria-setsize': count,
    onMouseDown: keepsTheCaret,
  };
}

function useStaysInSight(id: string, pointedAt: boolean): void {
  useEffect(() => {
    if (Platform.OS !== 'web' || !pointedAt) return;
    document.getElementById(id)?.scrollIntoView({ block: 'nearest' });
  }, [id, pointedAt]);
}

export function ListedLine({ entry, pointedAt, onChoose, ...said }: ListedLineProps) {
  const { value, label, detail } = entry;
  useStaysInSight(said.id, pointedAt);
  return (
    <Line
      {...saidOf(said)}
      aria-label={[label, detail].filter(Boolean).join(', ')}
      pointedAt={pointedAt}
      onPress={() => onChoose(value)}
    >
      <YStack flex={1} minW={0}>
        <Text text="left" fontSize="$3" numberOfLines={2}>
          {label}
        </Text>
        {detail ? (
          <Text text="left" fontSize="$2" numberOfLines={2} color="$textMuted">
            {detail}
          </Text>
        ) : null}
      </YStack>
      <View width={scale.icon.standard} shrink={0}>
        {said.chosen ? <Check size={scale.icon.standard} color="$accentText" /> : null}
      </View>
    </Line>
  );
}
