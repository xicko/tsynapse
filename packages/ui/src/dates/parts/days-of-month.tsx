import { isSameDay, type CalendarDate } from '@internationalized/date';
import { Platform } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { Cell } from './cell';
import { dayInWords, weekdays } from './day-text';
import { dayName, type AnyCalendarState } from './keys-in-calendar';

const gridCell = (chosen?: boolean) =>
  Platform.OS === 'web' ? ({ role: 'gridcell', 'aria-selected': chosen } as object) : {};

function DayNames() {
  return (
    <XStack aria-hidden>
      {weekdays.map((name) => (
        <View key={name} flex={1} items="center" py="$1">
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
  readonly onChoose: (day: CalendarDate) => void;
};

export function DaysOfMonth({ label, state, today, onChoose }: DaysOfMonthProps) {
  const { focusedDate, visibleRange } = state;
  return (
    <YStack role="grid" aria-label={label}>
      <DayNames />
      {Array.from({ length: state.getWeeksInMonth() }, (_, week) => (
        <XStack key={week} role="row">
          {state.getDatesInWeek(week).map((day, place) => {
            const isHere = day?.month === visibleRange.start.month;
            if (!day || !isHere) return <View key={place} flex={1} {...gridCell()} />;
            const isToday = isSameDay(day, today);
            const isChosen = state.isSelected(day);
            const isOff = state.isCellDisabled(day) || state.isCellUnavailable(day);
            const words = dayInWords(day.toString());
            return (
              <View
                key={place}
                flex={1}
                p="$0.5"
                {...gridCell(isChosen)}
                {...{ [dayName]: day.toString() }}
              >
                <Cell
                  role="button"
                  text={String(day.day)}
                  said={isToday ? `Today, ${words}` : words}
                  chosen={isChosen}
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
