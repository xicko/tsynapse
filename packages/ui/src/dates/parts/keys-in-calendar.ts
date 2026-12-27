import { endOfWeek, startOfWeek } from '@internationalized/date';
import { useDirection } from '@tamagui/use-direction';
import { useEffect, useRef } from 'react';
import { Platform } from 'react-native';
import type { CalendarState } from 'react-stately/useCalendarState';
import type { RangeCalendarState } from 'react-stately/useRangeCalendarState';

import { stepOf, useKeysInGrid } from './keys-in-grid';

export type AnyCalendarState = CalendarState | CalendarState<'multiple'> | RangeCalendarState;

export const locale = 'en-GB';
export const dayName = 'data-day';

function moveBy(state: AnyCalendarState, key: string, isLarge: boolean, direction: 'ltr' | 'rtl') {
  const step = stepOf(key, direction);
  if (step === 'before') state.focusPreviousDay();
  else if (step === 'after') state.focusNextDay();
  else if (step === 'above') state.focusPreviousRow();
  else if (step === 'below') state.focusNextRow();
  else if (key === 'PageUp') state.focusPreviousSection(isLarge);
  else if (key === 'PageDown') state.focusNextSection(isLarge);
  else if (key === 'Home') state.setFocusedDate(startOfWeek(state.focusedDate, locale));
  else if (key === 'End') state.setFocusedDate(endOfWeek(state.focusedDate, locale));
  else return false;
  return true;
}

type KeysInCalendar = {
  readonly state: AnyCalendarState;
  readonly showsDays: boolean;
  readonly takesFocus: boolean;
};

export function useKeysInCalendar({ state, showsDays, takesFocus }: KeysInCalendar) {
  const direction = useDirection();
  const movesFocus = useRef(takesFocus);
  const focused = state.focusedDate.toString();
  const { box, keys } = useKeysInGrid(({ key, shiftKey }) => {
    if (!showsDays) return false;
    movesFocus.current = moveBy(state, key, shiftKey, direction);
    return movesFocus.current;
  });

  useEffect(() => {
    if (Platform.OS !== 'web' || !movesFocus.current || !showsDays) return;
    movesFocus.current = false;
    box.current?.querySelector<HTMLElement>(`[${dayName}="${focused}"] button`)?.focus();
  }, [box, focused, showsDays]);

  const focusTheDay = () => {
    movesFocus.current = true;
  };
  return { keys, focusTheDay };
}
