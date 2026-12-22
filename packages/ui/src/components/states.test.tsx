import { fireEvent, screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { ErrorState, LoadingState, StaleNotice } from './states';

test('an error can be retried', () => {
  const onRetry = jest.fn();
  renderThemed(<ErrorState title="No nodes" message="The hub said no" onRetry={onRetry} />);
  expect(screen.getByText('The hub said no')).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Retry'));
  expect(onRetry).toHaveBeenCalledTimes(1);
});

test('an error without a retry shows no button', () => {
  renderThemed(<ErrorState title="No nodes" />);
  expect(screen.queryByText('Retry')).toBeNull();
});

test('loading says what is loading', () => {
  renderThemed(<LoadingState message="Fetching nodes…" />);
  expect(screen.getByText('Fetching nodes…')).toBeOnTheScreen();
});

test('a stale notice keeps its retry', () => {
  const onRetry = jest.fn();
  renderThemed(<StaleNotice message="Showing saved data" onRetry={onRetry} />);
  fireEvent.press(screen.getByText('Retry'));
  expect(onRetry).toHaveBeenCalledTimes(1);
});

test('a screen reader can reach a button by its label', () => {
  renderThemed(<ErrorState title="No nodes" onRetry={jest.fn()} />);
  expect(screen.getByRole('button', { name: 'Retry' })).toBeOnTheScreen();
});
