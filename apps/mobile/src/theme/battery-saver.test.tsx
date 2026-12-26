import { act, screen } from '@testing-library/react-native';
import { useAwake } from '@tsynapse/ui';
import { renderRouter } from 'expo-router/testing-library';
import { Text } from 'react-native';

import RootLayout from '@/app/_layout';
import { saveBattery } from '@/testing/fake-battery';

function Page() {
  return <Text>{useAwake() ? 'moves' : 'rests'}</Text>;
}

test('what turns on a page rests while the phone saves its battery', async () => {
  void renderRouter({ _layout: RootLayout, index: Page });
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(screen.getByText('moves')).toBeOnTheScreen();
  saveBattery(true);
  expect(screen.getByText('rests')).toBeOnTheScreen();
  saveBattery(false);
  expect(screen.getByText('moves')).toBeOnTheScreen();
});
