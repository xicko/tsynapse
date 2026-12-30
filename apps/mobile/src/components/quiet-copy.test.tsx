import { act, fireEvent, screen } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { renderInApp } from '@/testing/render-in-app';

import { QuietCopy } from './copy-button';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const button = () => screen.getByRole('button');
const wait = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('it says that the text is copied, and is itself again after 1.6 seconds', async () => {
  renderInApp(<QuietCopy label="Copy answer" text="Done." />);
  expect(button()).toHaveAccessibleName('Copy answer');
  expect(screen.getByText('Copy')).toBeOnTheScreen();
  fireEvent.press(button());
  await wait(500);
  expect(setStringAsync).toHaveBeenLastCalledWith('Done.');
  expect(button()).toHaveAccessibleName('Copied');
  await wait(1_600);
  expect(button()).toHaveAccessibleName('Copy answer');
  expect(screen.queryByText('Copied')).toBeNull();
});

test('it says when the text could not be copied', async () => {
  jest.mocked(setStringAsync).mockRejectedValueOnce(new Error('not allowed'));
  renderInApp(<QuietCopy label="Copy answer" text="Done." />);
  fireEvent.press(button());
  await wait(500);
  expect(button()).toHaveAccessibleName('Could not copy');
  expect(screen.getByText('Failed')).toBeOnTheScreen();
});
