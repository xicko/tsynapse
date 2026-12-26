import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Button } from '@tsynapse/ui';
import { Text } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useFolders } from '@/features/folders/folder-queries';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { MissingLine } from './missing-line';
import { PartsOfPage, usePageParts, useTellMissing } from './missing-parts';
import { QueryView } from './query-view';

const hub = installFakeHub();

function Row({ name }: { readonly name: string }) {
  const nodes = useNodes();
  useTellMissing(nodes, 'computers');
  return <Button onPress={() => void nodes.refetch()}>{`Ask ${name}`}</Button>;
}

function Parts() {
  useTellMissing(useDevices(), 'devices');
  return (
    <>
      <Row name="one" />
      <Row name="two" />
      <QueryView
        query={useFolders()}
        loading="Loading the folders…"
        failed="Could not load the folders"
      >
        {() => <Text>All folders</Text>}
      </QueryView>
    </>
  );
}

function Page() {
  const parts = usePageParts();
  return (
    <PartsOfPage value={parts}>
      <MissingLine parts={parts} />
      <Parts />
    </PartsOfPage>
  );
}

const line = () => screen.queryByText(/^Did not load/);

beforeEach(() => {
  hub.answer('get', '/folders', { items: [] });
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
});

test('names each part once, and asks again for all of them with one press', async () => {
  hub.fail('get', '/nodes', 500);
  hub.fail('get', '/devices', 500);
  renderWithHub(hub, <Page />);
  expect(
    await screen.findByText(/^Did not load: (computers, devices|devices, computers)$/),
  ).toBeOnTheScreen();
  const before = [hub.countOf('get', '/nodes'), hub.countOf('get', '/devices')];
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/devices', { items: [] });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  await waitFor(() => expect(line()).not.toBeOnTheScreen());
  expect([hub.countOf('get', '/nodes'), hub.countOf('get', '/devices')]).toEqual(
    before.map((count) => count + 1),
  );
});

test('says nothing while what came before is still shown', async () => {
  renderWithHub(hub, <Page />);
  await screen.findByText('All folders');
  hub.fail('get', '/nodes', 500);
  const before = hub.countOf('get', '/nodes');
  fireEvent.press(screen.getByRole('button', { name: 'Ask one' }));
  await waitFor(() => expect(hub.countOf('get', '/nodes')).toBe(before + 1));
  await act(() => new Promise((resolve) => setTimeout(resolve, 50)));
  expect(line()).not.toBeOnTheScreen();
});

test('says nothing about a part that an older hub does not have', async () => {
  hub.fail('get', '/nodes', 404);
  renderWithHub(hub, <Page />);
  await screen.findByText('All folders');
  await waitFor(() => expect(hub.countOf('get', '/nodes')).toBeGreaterThan(0));
  expect(line()).not.toBeOnTheScreen();
});

test('leaves the word to a page that says itself that it failed', async () => {
  hub.fail('get', '/nodes', 500);
  hub.fail('get', '/folders', 500);
  renderWithHub(hub, <Page />);
  expect(await screen.findByText('Could not load the folders')).toBeOnTheScreen();
  await waitFor(() => expect(line()).not.toBeOnTheScreen());
  hub.answer('get', '/folders', { items: [] });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('Did not load: computers')).toBeOnTheScreen();
});
