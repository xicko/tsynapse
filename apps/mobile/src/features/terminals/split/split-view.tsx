import { motion, settle } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View as Box, type DimensionValue } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { DividerLine } from '@/navigation/details/divider-line';

import type { Pane } from '../panes';

import { canDivide } from './can-divide';
import type { Area, Line } from './layout';
import { PaneTitle } from './pane-title';
import type { Split } from './use-split';

const curve = cubicBezier(...settle);
const half = 50;
const besideText = 8;
const whole: Area = { left: 0, top: 0, width: 100, height: 100 };

const percent = (value: number): DimensionValue => `${value}%`;

function placed({ left, top, width, height }: Area) {
  return {
    position: 'absolute',
    left: percent(left),
    top: percent(top),
    width: percent(width),
    height: percent(height),
  } as const;
}

type PlaceProps = {
  readonly area: Area | undefined;
  readonly isHeld: boolean;
  readonly onFocus: () => void;
  readonly children: ReactNode;
};

function Place({ area, isHeld, onFocus, children }: PlaceProps) {
  const duration = useReducedMotion() || isHeld ? 0 : motion.standard;
  const display = area ? 'flex' : 'none';
  if (!canDivide) return <Box style={{ flex: 1, display }}>{children}</Box>;
  return (
    <Animated.View
      onFocus={onFocus}
      style={{
        ...placed(area ?? whole),
        display,
        transitionProperty: ['left', 'top', 'width', 'height'],
        transitionDuration: duration,
        transitionTimingFunction: curve,
      }}
    >
      {children}
    </Animated.View>
  );
}

function SplitLine({ line, split }: { readonly line: Line; readonly split: Split }) {
  const { path, direction, share, area } = line;
  const { length, least, most } = split.limitsOf(line);
  const isAcross = direction === 'right';
  const place = isAcross
    ? { ...area, left: area.left + (area.width * share) / 100, width: 0 }
    : { ...area, top: area.top + (area.height * share) / 100, height: 0 };
  const shareOf = (value: number) => (value / length) * 100;
  return (
    <Box style={{ ...placed(place), flexDirection: isAcross ? 'row' : 'column' }}>
      <View
        position="absolute"
        t={0}
        l={0}
        {...(isAcross ? { b: 0, width: 1 } : { r: 0, height: 1 })}
        bg="$borderColor"
      />
      <DividerLine
        label={isAcross ? 'Width of the left terminals' : 'Height of the upper terminals'}
        orientation={isAcross ? 'vertical' : 'horizontal'}
        grip={besideText}
        value={(length * share) / 100}
        least={least}
        most={most}
        onMove={(value) => split.hold(path, shareOf(value))}
        onDone={(value) => split.letGo(path, shareOf(value))}
        onReset={() => split.letGo(path, half)}
      />
    </Box>
  );
}

type SplitViewProps = {
  readonly split: Split;
  readonly panes: readonly Pane[];
  readonly nameOf: (pane: Pane) => string;
  readonly children: (pane: Pane) => ReactNode;
};

export function SplitView({ split, panes, nameOf, children }: SplitViewProps) {
  const { activeId, areas, lines, isDivided, isHeld } = split;
  return (
    <View
      flex={1}
      display={activeId === undefined ? 'none' : 'flex'}
      onLayout={({ nativeEvent }) => {
        const { width, height } = nativeEvent.layout;
        if (width > 0 && height > 0) split.measure({ width, height });
      }}
    >
      {panes.map((pane) => {
        const { id } = pane.terminal;
        const activate = () => {
          if (id !== activeId) split.show(id);
        };
        return (
          <Place key={id} area={areas.get(id)} isHeld={isHeld} onFocus={activate}>
            {isDivided && areas.has(id) ? (
              <PaneTitle
                name={nameOf(pane)}
                active={id === activeId}
                onChoose={activate}
                onLeave={() => split.leave(id)}
              />
            ) : null}
            {children(pane)}
          </Place>
        );
      })}
      {lines.map((line) => (
        <SplitLine key={line.path} line={line} split={split} />
      ))}
    </View>
  );
}
