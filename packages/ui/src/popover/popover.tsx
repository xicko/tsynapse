import { t } from '@lingui/core/macro';
import { useDirection } from '@tamagui/use-direction';
import { useState, type ReactNode, type RefCallback } from 'react';
import { Modal, Platform, ScrollView, StyleSheet, type LayoutChangeEvent } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, YStack } from 'tamagui';

import { boxOf } from '../components/measured';
import { useCoversPage } from '../components/page-covers';
import { placeBeside, type Box } from '../components/place-beside';
import { reachable } from '../components/pressable';
import { Text } from '../components/text';
import { HintHostInside } from '../hint/hint-host';
import { scale } from '../theme/scale';
import { shadow } from '../theme/shadows';

const edge = scale.space[2];
const gap = scale.space[1.5];
const isWeb = Platform.OS === 'web';
const asWideAsItsWords = isWeb ? ({ width: 'max-content' } as object) : {};
const takesTheFocus = isWeb ? ({ tabIndex: -1, style: { outlineStyle: 'none' } } as object) : {};
const fromTheLeft = { direction: 'ltr' } as const;
const beside = isWeb
  ? { 'aria-hidden': true }
  : ({ ...reachable, role: 'button', 'aria-label': t`Close` } as const);

export type OpensPopover = {
  readonly ref: RefCallback<object>;
  readonly 'aria-expanded': boolean;
  readonly onPress: () => void;
};

type PopoverProps = {
  readonly title: string;
  readonly opener: (opens: OpensPopover) => ReactNode;
  readonly children: ReactNode | ((close: () => void) => ReactNode);
};

type OpenedProps = Pick<PopoverProps, 'title' | 'children'> & {
  readonly from: object | null;
  readonly onClose: () => void;
};

type Size = Pick<Box, 'width' | 'height'>;
type Room = Size & { readonly opener: Box };

function Opened({ title, from, onClose, children }: OpenedProps) {
  useCoversPage();
  const direction = useDirection();
  const insets = useSafeAreaInsets();
  const [room, setRoom] = useState<Room>();
  const [size, setSize] = useState<Size>();
  const { width = 0, height = 0, opener } = room ?? {};
  const within = {
    left: insets.left + edge,
    top: insets.top + edge,
    width: width - insets.left - insets.right - 2 * edge,
    height: height - insets.top - insets.bottom - 2 * edge,
  };
  const place = opener && size ? placeBeside({ beside: opener, size, within, gap }) : undefined;

  const measure = ({ nativeEvent: { layout } }: LayoutChangeEvent) => {
    const nowhere = { left: 0, top: 0, width: layout.width, height: 0 };
    setRoom({
      width: layout.width,
      height: layout.height,
      opener: boxOf(from) ?? nowhere,
    });
  };

  return (
    <View style={[StyleSheet.absoluteFill, fromTheLeft]} onLayout={measure}>
      {room ? (
        <YStack
          {...asWideAsItsWords}
          {...takesTheFocus}
          animation="quick"
          animateOnly={['opacity']}
          opacity={place ? 1 : 0}
          position="absolute"
          z="$lifted"
          l={place?.left ?? 0}
          t={place?.top ?? 0}
          maxW={Math.min(scale.width.narrow, within.width)}
          maxH={within.height}
          bg="$raised"
          rounded="$4"
          borderWidth="$line.hairline"
          borderColor="$borderColor"
          boxShadow={shadow.menu}
          onLayout={({ nativeEvent }: LayoutChangeEvent) => setSize(nativeEvent.layout)}
        >
          <ScrollView keyboardShouldPersistTaps="handled">
            <YStack p="$3" gap="$2" style={{ direction }}>
              <Text role="heading" aria-level={2} fontSize="$3" fontWeight="600">
                {title}
              </Text>
              {typeof children === 'function' ? children(onClose) : children}
            </YStack>
          </ScrollView>
        </YStack>
      ) : null}
      <View {...beside} testID="beside-popover" style={StyleSheet.absoluteFill} onPress={onClose} />
      <HintHostInside />
    </View>
  );
}

export function Popover({ title, opener, children }: PopoverProps) {
  const [open, setOpen] = useState(false);
  const [from, setFrom] = useState<object | null>(null);
  const close = () => setOpen(false);
  return (
    <>
      {opener({
        ref: setFrom,
        'aria-expanded': open,
        onPress: () => setOpen(true),
      })}
      <Modal
        transparent
        statusBarTranslucent
        navigationBarTranslucent
        animationType="none"
        aria-label={title}
        visible={open}
        onRequestClose={close}
      >
        <Opened title={title} from={from} onClose={close}>
          {children}
        </Opened>
      </Modal>
    </>
  );
}
