import { useDirection } from '@tamagui/use-direction';
import { useRef } from 'react';
import { XStack, type TamaguiTextElement } from 'tamagui';

import { cutHintName } from '../hint/watch-hints';

import { inTwoParts, isBlank, noName, onOneLine } from './name-parts';
import type { NameProps } from './name-props';
import { useClosedCut } from './rest-of-a-cut';
import { Text } from './text';

const exact = { whiteSpace: 'pre' } as const;
const startsAtTheLeft = { direction: 'ltr' } as const;

function InOneLine({ children, ...look }: Omit<NameProps, 'lines'>) {
  const [start, end] = inTwoParts(onOneLine(children));
  const isMirrored = useDirection() === 'rtl';
  const startPart = useRef<TamaguiTextElement>(null);
  const endPart = useRef<TamaguiTextElement>(null);
  useClosedCut(startPart, endPart, children, isMirrored);
  return (
    <XStack
      minW={0}
      maxW="100%"
      justify={end && isMirrored ? 'flex-end' : 'flex-start'}
      {...(end ? { style: startsAtTheLeft } : {})}
      {...{ [cutHintName]: children }}
    >
      <Text ref={startPart} {...look} shrink={1} minW={0} numberOfLines={1} {...exact}>
        {start}
      </Text>
      {end ? (
        <Text ref={endPart} {...look} {...exact} shrink={0}>
          {end}
        </Text>
      ) : null}
    </XStack>
  );
}

export function Name({ children, lines, ...look }: NameProps) {
  if (isBlank(children)) {
    return (
      <Text {...look} color="$textMuted">
        {noName}
      </Text>
    );
  }
  if (lines === 1) return <InOneLine {...look}>{children}</InOneLine>;
  return (
    <Text {...look} {...(lines ? { numberOfLines: lines } : {})}>
      {children}
    </Text>
  );
}
