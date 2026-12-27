import { act, screen } from '@testing-library/react-native';
import { AccessibilityInfo } from 'react-native';

import { renderThemed } from '../testing/render';
import { showToast } from '../toast/current-toast';
import { ToastHost } from '../toast/toast';

import { Spoken } from './spoken';
import { Text } from './text';

const listening = (enabled: boolean) =>
  jest.spyOn(AccessibilityInfo, 'isScreenReaderEnabled').mockResolvedValue(enabled);
const soon = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const regionOf = (words: string) =>
  screen.getByText(words).props['accessibilityLiveRegion'] as unknown;

beforeEach(() => jest.useFakeTimers());

afterEach(() => {
  jest.restoreAllMocks();
  jest.useRealTimers();
});

test('what appears becomes a region once it is there, because Android tells only then', async () => {
  listening(true);
  renderThemed(<Text role="status">Saved</Text>);
  await soon(0);
  expect(regionOf('Saved')).toBe('none');
  await soon(200);
  expect(regionOf('Saved')).toBe('polite');
});

test('what only tells its changes is a region from the start, because Android is silent then', async () => {
  listening(true);
  renderThemed(
    <>
      <Text aria-live="polite">3 of 4 online</Text>
      <Spoken role="status" onlyChanges testID="row" />
    </>,
  );
  await soon(0);
  expect(regionOf('3 of 4 online')).toBe('polite');
  expect(screen.getByTestId('row')).toHaveProp('accessibilityLiveRegion', 'polite');
});

test.each([
  ['an alert', { role: 'alert' }, 'assertive'],
  ['a part that is told when it changes', { 'aria-live': 'polite' }, 'polite'],
  ['a part that is silent for now', { role: 'status', 'aria-live': 'off' }, undefined],
  ['any other text', {}, undefined],
] as const)('%s is a region or not', async (_, props, expected) => {
  listening(false);
  renderThemed(<Text {...props}>Words</Text>);
  await soon(200);
  expect(regionOf('Words')).toBe(expected);
});

test('a card and a toast are told as a whole', async () => {
  listening(true);
  renderThemed(
    <>
      <Spoken role="alert" testID="card">
        <Text>Not saved</Text>
      </Spoken>
      <ToastHost />
    </>,
  );
  act(() => {
    showToast({ title: 'Copied' });
  });
  await soon(0);
  const toast = screen.getByRole('alert', { name: /Copied/ });
  expect(screen.getByTestId('card')).toHaveProp('accessibilityLiveRegion', 'none');
  expect(toast).toHaveProp('accessibilityLiveRegion', 'none');
  await soon(200);
  expect(screen.getByTestId('card')).toHaveProp('accessibilityLiveRegion', 'assertive');
  expect(toast).toHaveProp('accessibilityLiveRegion', 'polite');
});
