import { useEffect, useState } from 'react';
import { Platform } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { useAwake } from '../motion/awake';
import {
  rollBetween,
  textOf,
  type Roll,
  type RollingBy,
  type RollingPart,
} from '../motion/rolling-parts';
import { RollingRows, rollTakes, tabular, type RollingLook } from '../motion/rolling-rows';
import { Text, TextPart } from './text';

type RollingTextProps = RollingLook['text'] & {
  readonly parts: string | readonly RollingPart[];
  readonly looks?: RollingLook['looks'];
  readonly by?: RollingBy;
  readonly lines?: 1 | 2;
  readonly widest?: string;
};

type Seen = { readonly parts: readonly RollingPart[]; readonly roll?: Roll };

const asAround = Platform.OS === 'web' ? ({ whiteSpace: 'inherit' } as const) : {};
const unseen = { color: 'transparent' } as const;

function useRoll(parts: readonly RollingPart[], by: RollingBy, joins: boolean): Roll | undefined {
  const isCalm = useReducedMotion();
  const isAwake = useAwake();
  const [seen, setSeen] = useState<Seen>({ parts });
  const moves = isAwake && !isCalm;
  const isNew = textOf(seen.parts) !== textOf(parts);
  if (seen.roll ? !moves : isNew) {
    setSeen(moves ? { parts, roll: rollBetween(seen.parts, parts, { by, joins }) } : { parts });
  }

  useEffect(() => {
    if (!seen.roll) return undefined;
    const timer = setTimeout(() => setSeen({ parts: seen.parts }), rollTakes);
    return () => clearTimeout(timer);
  }, [seen]);

  return seen.roll;
}

export function RollingText({
  parts,
  looks,
  by = 'words',
  lines = 1,
  widest,
  ...text
}: RollingTextProps) {
  const all = typeof parts === 'string' ? [{ text: parts }] : parts;
  const roll = useRoll(all, by, lines === 1);
  const hidden = roll ? unseen : {};
  return (
    <View shrink={1} minW={0}>
      <Text {...text} {...tabular} {...hidden} numberOfLines={lines}>
        {all.map((part, index) => (
          <TextPart
            key={index}
            {...text}
            {...tabular}
            {...asAround}
            {...(part.look ? looks?.[part.look] : {})}
            {...hidden}
          >
            {part.text}
          </TextPart>
        ))}
      </Text>
      {widest === undefined ? null : (
        <Text {...text} {...tabular} aria-hidden height={0} opacity={0} numberOfLines={1}>
          {widest}
        </Text>
      )}
      {roll ? (
        <RollingRows
          key={textOf(roll.after)}
          roll={roll}
          wraps={lines > 1}
          text={text}
          looks={looks}
        />
      ) : null}
    </View>
  );
}
