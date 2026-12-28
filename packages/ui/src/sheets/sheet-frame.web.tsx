import { use, useEffect, useState } from 'react';
import { Modal, Pressable, StyleSheet } from 'react-native';
import { GestureDetector } from 'react-native-gesture-handler';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, YStack } from 'tamagui';

import { useShowsDialogs } from '../components/dialog-window';
import { ScrollingBody } from '../components/scrolling-body';
import { TypedInside } from '../components/typed-texts';
import { useTypedField } from '../components/use-typed-field';
import { motion, settle } from '../theme/motion';
import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';
import { ToastHost } from '../toast/toast';
import { FooterPlace, useFooter } from './sheet-footer';
import type { SheetForm, SheetFrameProps } from './sheet-frame-props';
import { SheetAround, useSheetAround } from './shown-sheets';
import { useFocusInside } from './use-focus-inside';
import { useLeaving } from './use-leaving';
import { usePullAway } from './use-pull-away';
import { useReachedByKeys } from './use-reached-by-keys';
import { scrollingBody } from './scrolling-body-of-sheet';
import { useWrongFields, WrongFieldsInside } from './wrong-fields';

const dimmed = oneOff('rgba(0, 0, 0, 0.3)', 'the page behind gets darker in light and dark');
const dialogWidth = oneOff(480, 'one column of a form, and buttons that stay together');

const places = {
  dialog: { items: 'center', justify: 'center', p: '$4' },
  wide: { items: 'center', justify: 'center', p: '$4' },
  panel: { items: 'flex-end' },
  edge: { items: 'center', justify: 'flex-end' },
  whole: {},
} as const;

const centred = { rounded: '$4', borderWidth: '$line.hairline' } as const;
const cards = {
  dialog: centred,
  wide: centred,
  panel: { grow: 1, borderInlineStartWidth: scale.line.hairline, borderStyle: 'solid' },
  edge: { borderTopLeftRadius: '$7', borderTopRightRadius: '$7' },
  whole: { grow: 1 },
} as const;

const inside = {
  dialog: { px: '$4', pt: '$3', pb: '$4' },
  wide: { px: '$4', pt: '$3', pb: '$4' },
  panel: { px: '$4', pt: '$3', pb: '$4' },
  edge: { px: '$4', pt: '$4', pb: '$5' },
  whole: { px: '$4', pt: '$4', pb: '$5' },
} as const;

const fadeIn = { from: { opacity: 0 }, to: { opacity: 1 } };
const fadeOut = { to: { opacity: 0 } };
const slideIn = { from: { transform: [{ translateY: '100%' }] } };
const slideOut = { to: { transform: [{ translateY: '100%' }] } };

function useMovement(slides: boolean) {
  const { isClosing, leave } = useSheetAround();
  const isCalm = useReducedMotion();
  const takes = isCalm ? 0 : slides ? motion.standard : motion.quick;
  useEffect(() => {
    if (!isClosing) return undefined;
    const timer = setTimeout(leave, takes);
    return () => clearTimeout(timer);
  }, [isClosing, leave, takes]);

  const moving = {
    animationDuration: takes,
    animationTimingFunction: cubicBezier(...settle),
    animationFillMode: 'forwards',
  } as const;
  const fade = { ...moving, animationName: isClosing ? fadeOut : fadeIn };
  const slide = { ...moving, animationName: isClosing ? slideOut : slideIn };
  return { dim: fade, card: slides ? slide : fade };
}

type SheetWindowProps = Omit<SheetFrameProps, 'inWideWindow' | 'fillsPhone'> & {
  readonly form: SheetForm | 'edge' | 'whole';
  readonly isOnTop: boolean;
  readonly leave: () => Promise<boolean>;
};

function SheetWindow(props: SheetWindowProps) {
  const { id, title, form, isOnTop, scrolls, header, children, onClose, leave } = props;
  const atTheEdge = form === 'edge';
  const isWhole = form === 'whole';
  const onPhone = atTheEdge || isWhole;
  const { top, bottom } = useSafeAreaInsets();
  const { body, placeCard, placeBody, placeButtons } = useFocusInside(isOnTop);
  const { measure, stop } = useReachedByKeys(body, title);
  const typedField = useTypedField(body);
  const wrongFields = useWrongFields({ view: body, scroller: scrollingBody });
  const pullAway = usePullAway(atTheEdge, leave);
  const { place, footer } = useFooter();
  const { pb, ...sides } = inside[form];
  const hasFooter = footer.length > 0;
  const Body = scrolls ? ScrollingBody : YStack;
  const movement = useMovement(onPhone);
  const pressOutside = () => {
    const field = typedField();
    if (field) field.focus();
    else onClose();
  };
  return (
    <View flex={1} {...places[form]}>
      <Animated.View style={[StyleSheet.absoluteFill, styles.dim, movement.dim]}>
        <Pressable
          testID={`${id}-backdrop`}
          aria-hidden
          tabIndex={-1}
          style={[StyleSheet.absoluteFill, styles.outside]}
          onPress={pressOutside}
        />
      </Animated.View>
      <Animated.View style={[styles[form], pullAway.style, movement.card]}>
        <YStack
          ref={placeCard}
          shrink={1}
          minH={0}
          pt={isWhole ? top : 0}
          pb={onPhone ? bottom : 0}
          bg="$raised"
          borderColor="$borderColor"
          overflow="hidden"
          {...cards[form]}
        >
          <GestureDetector gesture={pullAway.gesture}>
            <View px="$4" pt={atTheEdge ? '$1.5' : '$3'} gap="$2" shrink={0}>
              {atTheEdge ? (
                <View self="center" width="$7" height="$1" rounded="$round" bg="$borderStrong" />
              ) : null}
              {header}
            </View>
          </GestureDetector>
          <FooterPlace value={place}>
            <WrongFieldsInside value={wrongFields}>
              <Body
                ref={placeBody}
                grow={isWhole ? 1 : 0}
                shrink={1}
                minH={0}
                onLayout={measure}
                {...stop}
              >
                <YStack
                  shrink={1}
                  minH={0}
                  gap="$4"
                  {...sides}
                  pb={hasFooter ? '$2' : pb}
                  onLayout={measure}
                >
                  {children}
                </YStack>
              </Body>
            </WrongFieldsInside>
          </FooterPlace>
          {hasFooter ? (
            <YStack ref={placeButtons} shrink={0} gap="$3" px={sides.px} pt="$2" pb={pb}>
              {footer}
            </YStack>
          ) : null}
        </YStack>
      </Animated.View>
    </View>
  );
}

export function SheetFrame({ title, inWideWindow, fillsPhone, ...frame }: SheetFrameProps) {
  const onPhone = fillsPhone ? 'whole' : 'edge';
  const isWide = useShowsDialogs();
  const form = isWide ? inWideWindow : onPhone;
  const [isOnTop, setIsOnTop] = useState(false);
  const isLeaving = use(SheetAround)?.isClosing === true;
  const { inside, leave } = useLeaving(frame.onClose);
  return (
    <Modal
      transparent
      visible
      animationType="none"
      aria-label={title}
      testID={`${frame.id}-window`}
      onShow={() => setIsOnTop(true)}
      onRequestClose={() => void leave()}
    >
      <TypedInside value={inside}>
        <SheetWindow {...frame} title={title} form={form} isOnTop={isOnTop} leave={leave} />
      </TypedInside>
      <ToastHost coversButtons={!isWide && !isLeaving} />
    </Modal>
  );
}

const styles = StyleSheet.create({
  dim: { backgroundColor: dimmed },
  outside: { cursor: 'auto' },
  dialog: { width: '100%', maxWidth: dialogWidth, maxHeight: '90%' },
  wide: { width: '100%', maxWidth: scale.width.wide, maxHeight: '90%' },
  panel: { width: '100%', maxWidth: scale.width.narrow, height: '100%' },
  edge: { width: '100%', maxWidth: scale.width.wide, maxHeight: '90%' },
  whole: { width: '100%', height: '100%' },
});
