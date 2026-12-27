import { isSameDay, type CalendarDate } from '@internationalized/date';
import { Platform } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { Cell } from './cell';
import { dayInWords, weekdays } from './day-text';
import { dayName, type AnyCalendarState } from './keys-in-calendar';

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

type DaysOfMonthProps = {
  readonly label: string;
  readonly state: AnyCalendarState;
  readonly today: CalendarDate;
  readonly isChosen: (day: CalendarDate) => boolean;
  readonly onChoose: (day: CalendarDate) => void;
};

export function DaysOfMonth({ label, state, today, isChosen, onChoose }: DaysOfMonthProps) {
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
            const chosen = isChosen(day);
            const isOff = state.isCellDisabled(day) || state.isCellUnavailable(day);
            const words = dayInWords(day.toString());
            return (
              <View
                key={place}
                {...equalShare}
                {...gridCell(chosen)}
                {...{ [dayName]: day.toString() }}
              >
                <Cell
                  role="button"
                  text={String(day.day)}
                  said={isToday ? `Today, ${words}` : words}
                  chosen={chosen}
                  marked={isToday}
                  disabled={isOff}
                  inTabOrder={isSameDay(day, focusedDate)}
                  onPress={() => onChoose(day)}
                />
              </View>
            );
          })}
        </XStack>
      ))}
    </YStack>
  );
}
