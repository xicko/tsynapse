import { motion, settle } from '@tsynapse/ui';
import { createContext, use, useEffect, useState, type ReactNode } from 'react';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { View, XStack } from 'tamagui';

import { PaneDivider } from '../details/pane-divider';
import { PaneWidth, useContentSize } from '../layout-store';

import { usePanelWidth } from './use-panel-width';

const curve = cubicBezier(...settle);
const twoFrames = 60;

type PanelPlace = 'beside' | 'over';

const Place = createContext<PanelPlace | undefined>(undefined);

export const usePanelPlace = (): PanelPlace | undefined => use(Place);

function useMoving(open: boolean, duration: number): boolean {
  const [settled, setSettled] = useState(open);
  const moves = settled !== open;
  useEffect(() => {
    if (!moves) return undefined;
    const timer = setTimeout(() => setSettled(open), duration + twoFrames);
    return () => clearTimeout(timer);
  }, [moves, open, duration]);
  return moves;
}

type SidePanelProps = {
  readonly label: string;
  readonly panel: ReactNode;
  readonly children: ReactNode;
};

export function SidePanel({ label, panel, children }: SidePanelProps) {
  const { covers, ...divided } = usePanelWidth();
  const { width } = divided;
  const room = useContentSize().width;
  const duration = useReducedMotion() ? 0 : motion.standard;
  const open = panel !== null;
  const moves = useMoving(open, duration);
  const [last, setLast] = useState(panel);
  if (open && last !== panel) setLast(panel);
  if (!open && !moves && last !== null) setLast(null);

  const shape = covers
    ? ({ position: 'absolute', top: 0, bottom: 0, left: 0, width, opacity: open ? 1 : 0 } as const)
    : ({ position: 'relative', width: open ? width : 0, opacity: 1 } as const);

  return (
    <XStack flex={1}>
      <View flex={1} minW={0} aria-hidden={covers && open}>
        <PaneWidth value={covers || !open ? room : room - width}>{children}</PaneWidth>
      </View>
      {open && !covers ? <PaneDivider {...divided} /> : null}
      <Animated.View
        pointerEvents={open ? 'auto' : 'none'}
        style={{
          ...shape,
          overflow: 'hidden',
          transitionProperty: covers ? 'opacity' : 'width',
          transitionDuration: moves ? duration : 0,
          transitionTimingFunction: curve,
        }}
      >
        {open || moves ? (
          <View
            role="complementary"
            aria-label={label}
            flex={1}
            width={width}
            bg="$background"
            borderLeftWidth={covers ? 0 : 1}
            borderColor="$borderColor"
          >
            <Place value={covers ? 'over' : 'beside'}>
              <PaneWidth value={width}>{open ? panel : last}</PaneWidth>
            </Place>
          </View>
        ) : null}
      </Animated.View>
    </XStack>
  );
}
