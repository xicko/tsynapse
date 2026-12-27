import { router, useLocalSearchParams } from 'expo-router';
import { useEffect } from 'react';
import { create } from 'zustand';

import { textIn } from '@/components/keep-in-address';
import { themeChoices, type ThemeChoice } from '@/theme/theme-store';

import { directions, type Direction } from './in-direction';
import { amounts, type Amount } from './mock-data';

export type BarChoice = {
  readonly data: Amount;
  readonly theme: ThemeChoice;
  readonly direction: Direction;
};

const useLastChoiceStore = create<BarChoice>(() => ({
  data: 'usual',
  theme: 'system',
  direction: 'ltr',
}));

export const choose = (part: Partial<BarChoice>) => router.setParams(part);

export function useBarChoice(): BarChoice {
  const address = useLocalSearchParams();
  const lastData = useLastChoiceStore((last) => last.data);
  const lastTheme = useLastChoiceStore((last) => last.theme);
  const lastDirection = useLastChoiceStore((last) => last.direction);
  const data = amounts.find((one) => one === textIn(address, 'data')) ?? lastData;
  const theme = themeChoices.find((one) => one === textIn(address, 'theme')) ?? lastTheme;
  const direction = directions.find((one) => one === textIn(address, 'direction')) ?? lastDirection;

  useEffect(
    () => useLastChoiceStore.setState({ data, theme, direction }),
    [data, theme, direction],
  );
  return { data, theme, direction };
}
