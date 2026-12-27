import { t } from '@lingui/core/macro';
import { motion, settleCurve, Swap, Text, TextPart } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import type { LayoutChangeEvent } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { hasWords, paragraphsWith, useLiveStore, type LiveWords as Words } from './live-store';

const threeLines = 'A\nA\nA';
const look = { fontSize: '$2', lineHeight: '$2' } as const;

function useLastWords(draft: string): Words | undefined {
  const words = useLiveStore(({ byDraft }) => byDraft[draft]);
  const [last, setLast] = useState(words);
  if (words && words !== last) setLast(words);
  return words ?? last;
}

type RollingProps = { readonly room: number; readonly children: ReactNode };

function Rolling({ room, children }: RollingProps) {
  const isCalm = useReducedMotion();
  const [measured, setMeasured] = useState<{ height: number; isFirst: boolean }>();
  const measure = ({ nativeEvent }: LayoutChangeEvent) => {
    const { height } = nativeEvent.layout;
    setMeasured((last) => ({ height, isFirst: last === undefined }));
  };
  return (
    <Animated.View
      onLayout={measure}
      style={{
        transform: [{ translateY: Math.min(room - (measured?.height ?? 0), 0) }],
        transitionProperty: 'transform',
        transitionDuration: isCalm || (measured?.isFirst ?? true) ? 0 : motion.standard,
        transitionTimingFunction: settleCurve,
      }}
    >
      {children}
    </Animated.View>
  );
}

type ParagraphProps = { readonly settled: string; readonly open?: string };

function Paragraph({ settled, open = '' }: ParagraphProps) {
  return (
    <Text {...look} color="$color" textBreakStrategy="simple">
      {settled}
      {open ? (
        <TextPart {...look} color="$textMuted">
          {settled ? ` ${open}` : open}
        </TextPart>
      ) : null}
    </Text>
  );
}

function Paragraphs({ settled, open }: Pick<Words, 'settled' | 'open'>) {
  const isNew = open !== '' && paragraphsWith(settled, open).length > settled.length;
  const last = settled.length - 1;
  return (
    <>
      {settled.map((paragraph, index) => (
        <Paragraph key={index} settled={paragraph} open={index === last && !isNew ? open : ''} />
      ))}
      {isNew ? <Paragraph key={settled.length} settled="" open={open} /> : null}
    </>
  );
}

type LiveWordsProps = {
  readonly draft: string;
  readonly isRecording: boolean;
  readonly trouble: string | undefined;
};

export function LiveWords({ draft, isRecording, trouble }: LiveWordsProps) {
  const words = useLastWords(draft);
  const [room, setRoom] = useState(0);
  if (!words) return null;
  const { settled, open, comesLater } = words;
  const hint = comesLater ? t`Your words appear after Stop` : t`Your words appear here`;
  const note = trouble ?? (hasWords(words) ? undefined : isRecording ? hint : '');
  return (
    <View overflow="hidden" onLayout={({ nativeEvent }) => setRoom(nativeEvent.layout.height)}>
      <Text aria-hidden opacity={0} {...look}>
        {threeLines}
      </Text>
      <View position="absolute" t={0} l={0} r={0}>
        <Swap at={note ?? 'words'}>
          {note === undefined ? (
            <Rolling room={room}>
              <Paragraphs settled={settled} open={open} />
            </Rolling>
          ) : (
            <Text {...look} color="$textMuted">
              {note}
            </Text>
          )}
        </Swap>
      </View>
    </View>
  );
}
