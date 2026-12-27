import { TrueSheet } from '@lodev09/react-native-true-sheet';
import { useCallback, useReducer, useRef, type ContextType } from 'react';
import { ScrollView, StyleSheet, useWindowDimensions } from 'react-native';
import { SafeAreaInsetsContext } from 'react-native-safe-area-context';
import { useTheme, View, YStack } from 'tamagui';

import { HeightsAtOnce } from '../components/reveal';
import { HintHostInside } from '../hint/hint-host';
import { scale } from '../theme/scale';
import { ListInside } from './list-inside';
import { FooterPlace, useFooter } from './sheet-footer';
import type { SheetFrameProps } from './sheet-frame-props';
import { useNativeSheet } from './use-native-sheet';

type List = Parameters<NonNullable<ContextType<typeof ListInside>>>[0];

const noEdges = { top: 0, left: 0, right: 0, bottom: 0 };
const detents: ['auto'] = ['auto'];
const shareOfScreen = 0.85;
const buttonsBelow = { px: '$4', pt: '$2', pb: '$4', gap: '$3' } as const;
const roomBelow = { height: '$4' } as const;
const wholeField = { keyboardScrollOffset: scale.space[5] };
const grabber = { width: scale.size[7], height: scale.size[1], topMargin: scale.space[1] };

function useList() {
  const scrollableRef = useRef<List>(null);
  const [, tellTheSheet] = useReducer((times: number) => times + 1, 0);
  const setList = useCallback((list: List) => {
    scrollableRef.current = list;
    tellTheSheet();
  }, []);
  return { scrollableRef, setList };
}

export function SheetFrame({ id, title, scrolls, header, children }: SheetFrameProps) {
  const theme = useTheme();
  const { height } = useWindowDimensions();
  const { place, footer } = useFooter();
  const { scrollableRef, setList } = useList();
  const hasFooter = footer.length > 0;
  const body = (
    <YStack shrink={1} px="$4" pt="$4" pb="$2" gap="$4">
      {children}
    </YStack>
  );
  return (
    <HeightsAtOnce value>
      <TrueSheet
        {...useNativeSheet()}
        testID={id}
        detents={detents}
        initialDetentIndex={0}
        maxContentHeight={height * shareOfScreen}
        maxContentWidth={scale.width.wide}
        cornerRadius={scale.radius[7]}
        backgroundColor={theme.raised.val}
        dimOpacity={0.3}
        grabberOptions={{ ...grabber, color: theme.borderStrong.val }}
        accessibilityOptions={{ paneTitle: title }}
        scrollableRef={scrollableRef}
        scrollableOptions={wholeField}
        style={styles.content}
        header={
          <View px="$4" pt="$3">
            {header}
          </View>
        }
        footerOptions={{ position: 'absolute' }}
        footerStyle={hasFooter && { backgroundColor: theme.raised.val }}
        footer={<YStack {...(hasFooter ? buttonsBelow : roomBelow)}>{footer}</YStack>}
      >
        <FooterPlace value={place}>
          <ListInside value={setList}>
            {scrolls ? (
              <ScrollView ref={setList} keyboardShouldPersistTaps="handled">
                {body}
              </ScrollView>
            ) : (
              body
            )}
          </ListInside>
        </FooterPlace>
        <SafeAreaInsetsContext value={noEdges}>
          <HintHostInside />
        </SafeAreaInsetsContext>
      </TrueSheet>
    </HeightsAtOnce>
  );
}

const styles = StyleSheet.create({ content: { flexShrink: 1 } });
