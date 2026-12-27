import { act, fireEvent, screen } from '@testing-library/react-native';
import { Text } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { QueryView } from './query-view';
import { WaitingState } from './waiting-state';

const hub = installFakeHub();
const loading = 'Loading the computers…';

function Computers() {
  return (
    <QueryView query={useNodes()} loading={loading} failed="Could not load the computers">
      {(nodes) => <Text>{`${nodes.length} computers`}</Text>}
    </QueryView>
  );
}

const pass = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const retry = () => screen.queryByRole('button', { name: 'Retry' });

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('a retry leaves the request that hangs and asks anew', async () => {
  hub.answer('get', '/nodes', () => new Promise<never>(() => undefined));
  renderWithHub(hub, <Computers />);
  await pass(7_500);
  expect(retry()).toBeNull();
  await pass(1_000);
  expect(screen.getByText('This takes longer than usual.')).toBeOnTheScreen();

  hub.answer('get', '/nodes', { items: [] });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  await pass(500);
  expect(screen.getByText('0 computers')).toBeOnTheScreen();
  expect(hub.countOf('get', '/nodes')).toBe(2);
});

test('a retry that hangs, too, is offered again only after a while', async () => {
  hub.answer('get', '/nodes', () => new Promise<never>(() => undefined));
  renderWithHub(hub, <Computers />);
  await pass(8_500);
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  await pass(100);
  expect(retry()).toBeNull();
  expect(screen.getByText(loading)).toBeOnTheScreen();
  await pass(8_500);
  expect(retry()).toBeOnTheScreen();
});

test('offers no retry when nothing of the hub is on its way', async () => {
  renderWithHub(hub, <WaitingState message={loading} />);
  await pass(8_500);
  expect(screen.getByText('This takes longer than usual.')).toBeOnTheScreen();
  expect(retry()).toBeNull();
});
