import { motion, settleCurve } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View as Box, type DimensionValue } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { DividerLine } from '@/navigation/details/divider-line';

import { canDivide } from './can-divide';
import type { Area, Direction, Line, Size } from './layout';
import { PaneTitle } from './pane-title';

export type Split = {
  readonly activeId: string | undefined;
  readonly areas: ReadonlyMap<string, Area>;
  readonly lines: readonly Line[];
  readonly isHeld: boolean;
  readonly measure?: (room: Size) => void;
  readonly show: (id: string) => void;
  readonly leave: (id: string) => void;
  readonly limitsOf: (line: Line) => {
    readonly length: number;
    readonly least: number;
    readonly most: number;
  };
  readonly hold: (path: string, share: number) => void;
  readonly letGo: (path: string, share: number) => void;
};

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
  readonly onChoose: () => void;
  readonly children: ReactNode;
};

function Place({ area, isHeld, onChoose, children }: PlaceProps) {
  const duration = useReducedMotion() || isHeld ? 0 : motion.standard;
  const display = area ? 'flex' : 'none';
  if (!canDivide) return <Box style={{ flex: 1, display }}>{children}</Box>;
  return (
    <Animated.View
      onFocus={onChoose}
      onPointerDown={onChoose}
      style={{
        ...placed(area ?? whole),
        display,
        transitionProperty: ['left', 'top', 'width', 'height'],
        transitionDuration: duration,
        transitionTimingFunction: settleCurve,
      }}
    >
      {children}
    </Animated.View>
  );
}

type SplitLineProps = {
  readonly line: Line;
  readonly split: Split;
  readonly name: string;
};

function SplitLine({ line, split, name }: SplitLineProps) {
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
        label={name}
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

type SplitViewProps<Pane> = {
  readonly split: Split;
  readonly panes: readonly Pane[];
  readonly idOf: (pane: Pane) => string;
  readonly nameOf: (pane: Pane) => string;
  readonly nameOfLine: (direction: Direction) => string;
  readonly hides: (name: string) => string;
  readonly children: (pane: Pane) => ReactNode;
};

export function SplitView<Pane>({
  split,
  panes,
  idOf,
  nameOf,
  nameOfLine,
  hides,
  children,
}: SplitViewProps<Pane>) {
  const { activeId, areas, lines, isHeld } = split;
  return (
    <View
      flex={1}
      display={activeId === undefined ? 'none' : 'flex'}
      onLayout={({ nativeEvent }) => {
        const { width, height } = nativeEvent.layout;
        if (width > 0 && height > 0) split.measure?.({ width, height });
      }}
    >
      {panes.map((pane) => {
        const id = idOf(pane);
        const activate = () => {
          if (id !== activeId) split.show(id);
        };
        return (
          <Place key={id} area={areas.get(id)} isHeld={isHeld} onChoose={activate}>
            {areas.size > 1 && areas.has(id) ? (
              <PaneTitle
                name={nameOf(pane)}
                hides={hides}
                active={id === activeId}
                onLeave={() => split.leave(id)}
              />
            ) : null}
            {children(pane)}
          </Place>
        );
      })}
      {lines.map((line) => (
        <SplitLine key={line.path} line={line} split={split} name={nameOfLine(line.direction)} />
      ))}
    </View>
  );
}
