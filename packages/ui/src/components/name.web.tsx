import { useDirection } from '@tamagui/use-direction';
import { Text, XStack } from 'tamagui';

import { cutHintName } from '../hint/watch-hints';

import { inTwoParts, isBlank, noName } from './name-parts';
import type { NameProps } from './name-props';

const exact = { whiteSpace: 'pre' } as const;
const startsAtTheLeft = { direction: 'ltr' } as const;

function InOneLine({ children, ...look }: Omit<NameProps, 'lines'>) {
  const [start, end] = inTwoParts(children);
  const isMirrored = useDirection() === 'rtl';
  return (
    <XStack
      minW={0}
      maxW="100%"
      justify={end && isMirrored ? 'flex-end' : 'flex-start'}
      {...(end ? { style: startsAtTheLeft } : {})}
      {...{ [cutHintName]: children }}
    >
      <Text {...look} {...exact} shrink={1} minW={0} numberOfLines={1}>
        {start}
      </Text>
      {end ? (
        <Text {...look} {...exact} shrink={0}>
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
