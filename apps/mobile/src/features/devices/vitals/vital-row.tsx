import { endGoesBelow, hasLargeLetters, RowPicture, Text, type RowIcon } from '@tsynapse/ui';
import { ThinLine } from '@tsynapse/ui/content/thin-line';
import { useMemo, type ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { FactFold } from '../fact-section';

import { lineOf, type SteppedHistory, type VitalPart } from './vital-line';

type LineProps = { readonly part: VitalPart; readonly history: SteppedHistory | undefined };

function Before({ part, history }: LineProps) {
  const line = useMemo(() => history && lineOf(part, history), [part, history]);
  return line ? <ThinLine {...line} /> : <View flex={1} />;
}

type VitalWordsProps = {
  readonly icon: RowIcon;
  readonly label: string;
  readonly value: string;
  readonly said?: string | undefined;
  readonly isKnown?: boolean;
  readonly line?: LineProps;
};

export function VitalWords({ icon, label, value, said, isKnown = true, line }: VitalWordsProps) {
  return (
    <XStack items="center" gap="$2" minH="$7">
      <RowPicture icon={icon} />
      <XStack {...endGoesBelow} items="center" columnGap="$3" flex={1} minW={0}>
        <Text
          width={hasLargeLetters() ? 'auto' : '$11'}
          minW="$11"
          maxW="100%"
          shrink={0}
          fontSize="$3"
          color="$textMuted"
        >
          {label}
        </Text>
        {line ? <Before {...line} /> : <View flex={1} />}
        {value ? (
          <Text
            shrink={0}
            minW="$11"
            maxW="100%"
            ml="auto"
            text="right"
            fontSize="$3"
            fontWeight={isKnown ? '500' : '400'}
            color={isKnown ? '$color' : '$textMuted'}
            fontVariant={['tabular-nums']}
            aria-label={said}
          >
            {value}
          </Text>
        ) : null}
      </XStack>
    </XStack>
  );
}

type VitalRowProps = VitalWordsProps & {
  readonly open: boolean;
  readonly onToggle: (open: boolean) => void;
  readonly children: ReactNode;
};

export function VitalRow({ open, onToggle, children, ...words }: VitalRowProps) {
  const { label, value, said = value } = words;
  return (
    <FactFold
      open={open}
      name={[label, said].filter(Boolean).join(', ')}
      head={<VitalWords {...words} />}
      onToggle={onToggle}
    >
      {children}
    </FactFold>
  );
}
