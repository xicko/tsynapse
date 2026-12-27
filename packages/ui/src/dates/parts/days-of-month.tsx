import { isSameDay, type CalendarDate } from '@internationalized/date';
import { t } from '@lingui/core/macro';
import { useDirection } from '@tamagui/use-direction';
import type { ReactNode } from 'react';
import { Platform } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { Cell } from './cell';
import { dayInWords, weekdays } from './day-text';
import { dayName, type AnyCalendarState } from './keys-in-calendar';
import { Text } from '../../components/text';

const equalShare = { grow: 1, shrink: 1, flexBasis: 0, minW: 0, py: '$0.5' } as const;

const mostWeeksInAMonth = 6;

const gridCell = (chosen?: boolean) =>
  Platform.OS === 'web' ? ({ role: 'gridcell', 'aria-selected': chosen } as object) : {};

function DayNames() {
  return (
    <XStack aria-hidden>
      {weekdays.map((name) => (
        <View key={name} {...equalShare} items="center">
          <Text fontSize="$1" color="$textMuted">
            {name}
          </Text>
        </View>
      ))}
    </XStack>
  );
}

type PlaceInSpan = 'only' | 'first' | 'between' | 'last';

export type DayLook = { readonly chosen: boolean; readonly span?: PlaceInSpan };

const saidInSpan = {
  only: t`first and last day`,
  first: t`first day`,
  between: t`in between`,
  last: t`last day`,
} as const satisfies Record<PlaceInSpan, string>;

type BandProps = { readonly span: PlaceInSpan | undefined; readonly children: ReactNode };

function Band({ span, children }: BandProps) {
  const isMirrored = useDirection() === 'rtl';
  if (!span || span === 'only') return <View>{children}</View>;
  const left = span === (isMirrored ? 'last' : 'first') ? '$4' : 0;
  const right = span === (isMirrored ? 'first' : 'last') ? '$4' : 0;
  return (
    <View
      bg="$accentSurface"
      borderTopLeftRadius={left}
      borderBottomLeftRadius={left}
      borderTopRightRadius={right}
      borderBottomRightRadius={right}
    >
      {children}
    </View>
  );
}

type DaysOfMonthProps = {
  readonly label: string;
  readonly state: AnyCalendarState;
  readonly today: CalendarDate;
  readonly lookOf: (day: CalendarDate) => DayLook;
  readonly onReach?: ((day: CalendarDate) => void) | undefined;
  readonly onChoose: (day: CalendarDate) => void;
};

export function DaysOfMonth({ label, state, today, lookOf, onReach, onChoose }: DaysOfMonthProps) {
  const { focusedDate, visibleRange } = state;
  const weeks = state.getWeeksInMonth();
  return (
    <YStack role="grid" aria-label={label}>
      <DayNames />
      {Array.from({ length: mostWeeksInAMonth }, (_, week) => (
        <XStack key={week} role="row" aria-hidden={week >= weeks}>
          {state.getDatesInWeek(week).map((day, place) => {
            const isHere = day?.month === visibleRange.start.month;
            if (!day || !isHere) {
              return (
                <View key={place} {...equalShare} {...gridCell()}>
                  <View minH="$8" />
                </View>
              );
            }
            const isToday = isSameDay(day, today);
            const { chosen, span } = lookOf(day);
            const isOff = state.isCellDisabled(day) || state.isCellUnavailable(day);
            const words = [
              isToday && t`Today`,
              dayInWords(day.toString()),
              span && saidInSpan[span],
            ];
            return (
              <View
                key={place}
                {...equalShare}
                {...gridCell(chosen)}
                {...{ [dayName]: day.toString() }}
              >
                <Band span={span}>
                  <Cell
                    role="button"
                    text={String(day.day)}
                    said={words.filter(Boolean).join(', ')}
                    chosen={chosen}
                    marked={isToday}
                    inSpan={span === 'between'}
                    disabled={isOff}
                    inTabOrder={isSameDay(day, focusedDate)}
                    onReach={onReach && (() => onReach(day))}
                    onPress={() => onChoose(day)}
                  />
                </Band>
              </View>
            );
          })}
        </XStack>
      ))}
    </YStack>
  );
}
