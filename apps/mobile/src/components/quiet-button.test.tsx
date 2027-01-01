import { act, fireEvent, screen } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { renderInApp } from '@/testing/render-in-app';

import { CopyButton } from './copy-button';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

beforeEach(() => jest.useFakeTimers());

afterEach(() => jest.useRealTimers());

const button = (name: string) => screen.getByRole('button', { name });

test('what copies says so for a moment, and then offers it again', async () => {
  renderInApp(<CopyButton label="Copy the words" text="some words" />);
  fireEvent.press(button('Copy the words'));
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(button('Copied')).toBeOnTheScreen();
  expect(setStringAsync).toHaveBeenCalledWith('some words');
  await act(() => jest.advanceTimersByTimeAsync(1_600));
  expect(button('Copy the words')).toBeOnTheScreen();
});
