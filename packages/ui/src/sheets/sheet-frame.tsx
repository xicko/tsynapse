import { TrueSheet } from '@lodev09/react-native-true-sheet';
import { useMemo, useState, type ContextType } from 'react';
import { ScrollView, StyleSheet, useWindowDimensions } from 'react-native';
import { useTheme, View, YStack } from 'tamagui';

import { HeightsAtOnce } from '../components/reveal';
import { ListInside } from './list-inside';
import { FooterPlace, useFooter } from './sheet-footer';
import type { SheetFrameProps } from './sheet-frame-props';
import { useNativeSheet } from './use-native-sheet';

type List = Parameters<NonNullable<ContextType<typeof ListInside>>>[0];

const detents: ['auto'] = ['auto'];
const shareOfScreen = 0.85;
const wholeField = { keyboardScrollOffset: 24 };

export function SheetFrame({ id, title, scrolls, header, children }: SheetFrameProps) {
  const theme = useTheme();
  const { height } = useWindowDimensions();
  const { place, footer } = useFooter();
  const [list, setList] = useState<List>(null);
  const scrollableRef = useMemo(() => ({ current: list }), [list]);
  const hasFooter = footer.length > 0;
  const body = (
    <YStack shrink={1} px="$4" pt="$4" pb={hasFooter ? '$2' : '$5'} gap="$4">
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
        maxContentWidth={640}
        cornerRadius={24}
        backgroundColor={theme.raised.val}
        dimOpacity={0.3}
        grabberOptions={{ width: 40, height: 4, topMargin: 5, color: theme.borderStrong.val }}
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
        footer={
          <YStack {...(hasFooter ? { px: '$4', pt: '$2', pb: '$4', gap: '$3' } : {})}>
            {footer}
          </YStack>
        }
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
      </TrueSheet>
    </HeightsAtOnce>
  );
}

const styles = StyleSheet.create({ content: { flexShrink: 1 } });
