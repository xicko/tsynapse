import { useQuery } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Text } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { QueryView } from './query-view';

const hub = installFakeHub();
const often = 1_000;

function Folders() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: ['folders', 'of the test'],
    queryFn: ({ signal }) => unwrap(api.GET('/folders', { signal })),
    refetchInterval: often,
    retry: false,
  });
  return (
    <QueryView query={query} loading="Loading the folders…" failed="Could not load the folders">
      {() => <Text>All folders</Text>}
    </QueryView>
  );
}

const asked = () => hub.countOf('get', '/folders');

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('a failure stays while the page asks again by itself, and leaves with a press', async () => {
  hub.fail('get', '/folders', 500);
  renderWithHub(hub, <Folders />);
  expect(await screen.findByText('Could not load the folders')).toBeOnTheScreen();

  const answer = createGate();
  hub.answer('get', '/folders', async () => {
    await answer.pass();
    return { items: [] };
  });
  const before = asked();
  await act(() => jest.advanceTimersByTimeAsync(often + 100));
  expect(asked()).toBe(before + 1);
  expect(screen.getByText('Could not load the folders')).toBeOnTheScreen();

  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('Loading the folders…')).toBeOnTheScreen();
  answer.open();
  await waitFor(() => expect(screen.getByText('All folders')).toBeOnTheScreen());
});
