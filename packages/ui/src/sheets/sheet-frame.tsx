import { TrueSheet, type TrueSheetProps } from '@lodev09/react-native-true-sheet';
import { useCallback, useReducer, useRef, type ContextType } from 'react';
import { ScrollView, StyleSheet, useWindowDimensions, type ScrollViewInstance } from 'react-native';
import { SafeAreaInsetsContext } from 'react-native-safe-area-context';
import { useTheme, View, YStack, type TamaguiElement } from 'tamagui';

import { boxOf } from '../components/measured';
import { HeightsAtOnce } from '../components/reveal';
import { TypedInside } from '../components/typed-texts';
import { HintHostInside } from '../hint/hint-host';
import { scale } from '../theme/scale';
import { ListInside } from './list-inside';
import { FooterPlace, useFooter } from './sheet-footer';
import type { SheetFrameProps } from './sheet-frame-props';
import { useLeaving } from './use-leaving';
import { useNativeSheet } from './use-native-sheet';
import { useWrongFields, WrongFieldsInside, type Scroller } from './wrong-fields';

type List = Parameters<NonNullable<ContextType<typeof ListInside>>>[0];

const noEdges = { top: 0, left: 0, right: 0, bottom: 0 };
const shareOfScreen = 0.85;
const buttonsBelow = { px: '$4', pt: '$2', pb: '$4', gap: '$3' } as const;
const roomBelow = { height: '$4' } as const;
const wholeField = { keyboardScrollOffset: scale.space[5] };
const wholePhone = {
  detents: [1],
  cornerRadius: 0,
  grabber: false,
  draggable: false,
} satisfies Partial<TrueSheetProps>;
const grabber = { width: scale.size[7], height: scale.size[1], topMargin: scale.space[1] };

const atTheEdge = (height: number) =>
  ({
    detents: ['auto'],
    cornerRadius: scale.radius[7],
    maxContentHeight: height * shareOfScreen,
  }) satisfies Partial<TrueSheetProps>;

function useList() {
  const scrollableRef = useRef<List>(null);
  const [, tellTheSheet] = useReducer((times: number) => times + 1, 0);
  const setList = useCallback((list: List) => {
    scrollableRef.current = list;
    tellTheSheet();
  }, []);
  return { scrollableRef, setList };
}

const scrollView: Scroller<ScrollViewInstance> = {
  topOfContent: (view) => boxOf(view.getInnerViewRef())?.top,
  scrollTo: (view, y, animated) => view.scrollTo({ y, animated }),
};

export function SheetFrame(props: SheetFrameProps) {
  const { id, title, scrolls, fillsPhone, header, children, onClose } = props;
  const { holdsTyped, inside, leave } = useLeaving(onClose);
  const theme = useTheme();
  const { width, height } = useWindowDimensions();
  const isWhole = fillsPhone && width < scale.width.wide;
  const { place, footer } = useFooter();
  const { scrollableRef, setList } = useList();
  const view = useRef<ScrollViewInstance>(null);
  const buttons = useRef<TamaguiElement>(null);
  const wrongFields = useWrongFields({ view, buttons, scroller: scrollView });
  const setView = useCallback(
    (scroller: ScrollViewInstance | null) => {
      view.current = scroller;
      setList(scroller);
    },
    [view, setList],
  );
  const hasFooter = footer.length > 0;
  const body = (
    <YStack shrink={1} px="$4" pt="$4" pb="$2" gap="$4">
      <TypedInside value={inside}>{children}</TypedInside>
    </YStack>
  );
  return (
    <HeightsAtOnce value>
      <TrueSheet
        {...useNativeSheet()}
        testID={id}
        initialDetentIndex={0}
        dismissible={!holdsTyped}
        onDismissAttempt={() => void leave()}
        maxContentWidth={scale.width.wide}
        {...(isWhole ? wholePhone : atTheEdge(height))}
        backgroundColor={theme.raised.val}
        dimOpacity={0.3}
        grabberOptions={{ ...grabber, color: theme.borderStrong.val }}
        accessibilityOptions={{ paneTitle: title }}
        scrollableRef={scrollableRef}
        scrollableOptions={wholeField}
        style={isWhole ? styles.whole : styles.content}
        header={
          <View px="$4" pt="$3">
            {header}
          </View>
        }
        footerOptions={{ position: 'absolute' }}
        footerStyle={hasFooter && { backgroundColor: theme.raised.val }}
        footer={
          <YStack ref={buttons} {...(hasFooter ? buttonsBelow : roomBelow)}>
            {footer}
          </YStack>
        }
      >
        <FooterPlace value={place}>
          <WrongFieldsInside value={wrongFields}>
            <ListInside value={setList}>
              {scrolls ? (
                <ScrollView ref={setView} keyboardShouldPersistTaps="handled">
                  {body}
                </ScrollView>
              ) : (
                body
              )}
            </ListInside>
          </WrongFieldsInside>
        </FooterPlace>
        <SafeAreaInsetsContext value={noEdges}>
          <HintHostInside />
        </SafeAreaInsetsContext>
      </TrueSheet>
    </HeightsAtOnce>
  );
}

const styles = StyleSheet.create({ content: { flexShrink: 1 }, whole: { flex: 1 } });
