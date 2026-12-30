import { codeStyle, oneOff, SmoothHeight, Text, textBeforeAnEnd } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { Platform, ScrollView, type LayoutChangeEvent } from 'react-native';
import { View } from 'tamagui';

import { revealHidden } from '@/components/plain-text';

import { doubleTap } from './request';
import { useReadToEnd } from './use-read-to-end';

const linesAtFirst = 2;
const rounding = 1;
const tallest = oneOff(200, 'the answers and some of the conversation stay in view below it');
const focusable = Platform.OS === 'web' ? { tabIndex: 0 as const } : {};

function useHeight() {
  const [height, setHeight] = useState(0);
  const onLayout = ({ nativeEvent }: LayoutChangeEvent) => setHeight(nativeEvent.layout.height);
  return { height, onLayout };
}

export function useCardWords() {
  const [isOpen, setIsOpen] = useState(false);
  const [wasOpenLongEnough, setWasOpenLongEnough] = useState(false);
  const shown = useHeight();
  const whole = useHeight();
  const { reachedEnd, scroller, endMarker } = useReadToEnd();

  useEffect(() => {
    if (!isOpen) return undefined;
    const timer = setTimeout(() => setWasOpenLongEnough(true), doubleTap);
    return () => clearTimeout(timer);
  }, [isOpen]);

  const isMeasured = shown.height > 0 && whole.height > 0;
  const isCut = isMeasured && whole.height > shown.height + rounding;
  return {
    isOpen,
    toggle: () => setIsOpen((before) => !before),
    isCut,
    reachedEnd,
    wasRead: (isMeasured && !isCut) || (reachedEnd && wasOpenLongEnough),
    tellShown: shown.onLayout,
    tellWhole: whole.onLayout,
    scroller,
    endMarker,
  };
}

type WordsProps = {
  readonly title: string;
  readonly asked: string;
  readonly isCode: boolean;
  readonly lines?: number;
};

function Words({ title, asked, isCode, lines }: WordsProps) {
  return (
    <Text fontSize="$2" {...(lines === undefined ? {} : { numberOfLines: lines })}>
      <Text fontSize="$2" fontWeight="600">
        {revealHidden(title)}
      </Text>
      {'  '}
      <Text fontSize="$2" {...(isCode ? { style: codeStyle } : {})}>
        {revealHidden(asked)}
      </Text>
    </Text>
  );
}

type CardWordsProps = Omit<WordsProps, 'lines'> & {
  readonly words: ReturnType<typeof useCardWords>;
};

export function CardWords({ words, ...said }: CardWordsProps) {
  const { isOpen, tellShown, tellWhole, scroller, endMarker } = words;
  return (
    <View {...textBeforeAnEnd()}>
      <SmoothHeight keeps="bottom">
        {isOpen ? (
          <ScrollView
            {...scroller}
            {...focusable}
            testID="whole request"
            nestedScrollEnabled
            style={{ maxHeight: tallest, flexGrow: 0 }}
          >
            <Words {...said} />
            <View {...endMarker} />
          </ScrollView>
        ) : (
          <View testID="words shown" onLayout={tellShown}>
            <Words {...said} lines={linesAtFirst} />
          </View>
        )}
      </SmoothHeight>
      <View aria-hidden height={0} overflow="hidden" pointerEvents="none">
        <View testID="words in full" position="absolute" t={0} l={0} r={0} onLayout={tellWhole}>
          <Words {...said} />
        </View>
      </View>
    </View>
  );
}

export function FewWords(said: Omit<WordsProps, 'lines'>) {
  return <Words {...said} lines={linesAtFirst} />;
}
