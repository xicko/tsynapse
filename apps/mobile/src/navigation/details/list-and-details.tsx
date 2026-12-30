import { EmptyState, motion, settleCurve, Swap } from '@tsynapse/ui';
import { useDeferredValue, useState, type ReactNode } from 'react';
import { Platform, useWindowDimensions } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { View, XStack } from 'tamagui';

import { PaneWidth, useContentSize, useHasDetails } from '../layout-store';
import { useMoving } from '../use-moving';
import { useListKeys } from './list-keys';
import { PaneDivider } from './pane-divider';
import { RestsHidden } from './rests-hidden';
import { showNothing } from './shown-item';
import { TellEmpty } from './tell-empty';
import { useListWidth } from './use-list-width';

const slides = Platform.OS === 'web';

type ListPaneProps = {
  readonly beside: boolean;
  readonly width: number;
  readonly children: ReactNode;
};

function ListPane({ beside, width, children }: ListPaneProps) {
  const window = useWindowDimensions();
  const duration = useReducedMotion() ? 0 : motion.standard;
  const moves = useMoving(beside, duration);
  if (!slides) return <View {...(beside ? { width } : { flex: 1 })}>{children}</View>;
  return (
    <Animated.View
      style={{
        width: '100%',
        maxWidth: beside ? width : window.width,
        flexShrink: beside ? 0 : 1,
        transitionProperty: 'maxWidth',
        transitionDuration: moves ? duration : 0,
        transitionTimingFunction: settleCurve,
      }}
    >
      {children}
    </Animated.View>
  );
}

type ListAndDetailsProps = {
  readonly shown: string | undefined;
  readonly nothing: { readonly title: string; readonly message: string };
  readonly details: (itemId: string) => ReactNode;
  readonly sides?: 1 | 2 | undefined;
  readonly stays?: boolean;
  readonly alone?: boolean;
  readonly slim?: boolean;
  readonly onLeave?: () => void;
  readonly children: ReactNode;
};

export function ListAndDetails({
  shown,
  nothing,
  details,
  sides = 1,
  stays = false,
  alone = false,
  slim = false,
  onLeave = showNothing,
  children,
}: ListAndDetailsProps) {
  const hasDetails = useHasDetails() && !alone;
  const content = useContentSize();
  const panes = useListKeys(hasDetails, shown, onLeave);
  const drawn = useDeferredValue(shown);
  const pane = useListWidth(sides, slim);
  const [isEmpty, setIsEmpty] = useState(false);
  const isQuiet = isEmpty && !shown;
  const [kept, setKept] = useState<string>();
  const itemId = shown && (drawn ?? kept);
  if (stays && hasDetails && kept !== itemId) setKept(itemId);
  const inPane = hasDetails ? itemId : kept;
  return (
    <XStack flex={1} bg="$background">
      <ListPane beside={hasDetails} width={pane.width}>
        <View {...panes.list} flex={1} {...(slim && hasDetails ? { bg: '$aside' } : {})}>
          <PaneWidth value={hasDetails ? pane.width : undefined}>
            <TellEmpty value={setIsEmpty}>{children}</TellEmpty>
          </PaneWidth>
        </View>
      </ListPane>
      {hasDetails ? <PaneDivider {...pane} /> : null}
      {hasDetails || kept ? (
        <RestsHidden hidden={!hasDetails}>
          <View
            {...panes.details}
            flex={1}
            display={hasDetails ? 'flex' : 'none'}
            minW={0}
            borderLeftWidth="$line.hairline"
            borderColor="$borderColor"
          >
            <Swap
              quick
              at={inPane ? (stays ? 'shown' : inPane) : isQuiet ? 'quiet' : ''}
              style={{ flex: 1 }}
            >
              {inPane ? (
                <PaneWidth value={content.width - pane.width}>{details(inPane)}</PaneWidth>
              ) : isQuiet ? null : (
                <EmptyState title={nothing.title} message={nothing.message} />
              )}
            </Swap>
          </View>
        </RestsHidden>
      ) : null}
    </XStack>
  );
}
