import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Button, ErrorState, StaleNotice } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { Text } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useFolders } from '@/features/folders/folder-queries';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { HearsPage } from './hears-page';
import { MissingLine } from './missing-line';
import { PartsOfPage, usePageParts, useTellMissing } from './missing-parts';
import { QueryView } from './query-view';

const hub = installFakeHub();

function Row({ name }: { readonly name: string }) {
  const nodes = useNodes();
  useTellMissing(nodes, 'computers');
  return <Button onPress={() => void nodes.refetch()}>{`Ask ${name}`}</Button>;
}

type PartsProps = { readonly expectsDevices?: boolean };

function Parts({ expectsDevices }: PartsProps) {
  useTellMissing(useDevices(), 'devices', expectsDevices);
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

function Page({ children, ...props }: PartsProps & { readonly children?: ReactNode }) {
  const parts = usePageParts();
  return (
    <PartsOfPage value={parts}>
      <MissingLine parts={parts} />
      <HearsPage parts={parts}>
        <Parts {...props} />
        {children}
      </HearsPage>
    </PartsOfPage>
  );
}

function PageOfComputer() {
  const [isAway, setAway] = useState(true);
  return (
    <>
      <Page expectsDevices={!isAway} />
      <Button onPress={() => setAway(false)}>Computer is back</Button>
    </>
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

test('says nothing about a part that the page does not expect now', async () => {
  hub.fail('get', '/devices', 500);
  renderWithHub(hub, <PageOfComputer />);
  await screen.findByText('All folders');
  await waitFor(() => expect(hub.countOf('get', '/devices')).toBeGreaterThan(0));
  expect(line()).not.toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Computer is back' }));
  expect(await screen.findByText('Did not load: devices')).toBeOnTheScreen();
});

test('does not offer to ask again for what this device may not see', async () => {
  hub.fail('get', '/nodes', 403);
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

const retry = () => undefined;

function ShownOnPress({ children }: { readonly children: ReactNode }) {
  const [isShown, setShown] = useState(false);
  return (
    <>
      <Button onPress={() => setShown(!isShown)}>Turn</Button>
      {isShown ? children : null}
    </>
  );
}

const turn = () => fireEvent.press(screen.getByRole('button', { name: 'Turn' }));

test.each([
  ['an old state', <StaleNotice key="old" message="Showing saved data." onRetry={retry} />],
  ['a failure without another try', <ErrorState key="end" title="It asks for a password" />],
])('leaves the word to a part of the page that shows %s', async (_, shown) => {
  hub.fail('get', '/nodes', 500);
  renderWithHub(
    hub,
    <Page>
      <ShownOnPress>{shown}</ShownOnPress>
    </Page>,
  );
  expect(await screen.findByText('Did not load: computers')).toBeOnTheScreen();
  turn();
  await waitFor(() => expect(line()).not.toBeOnTheScreen());
  turn();
  expect(await screen.findByText('Did not load: computers')).toBeOnTheScreen();
});

test('leaves the word to a sheet above the page, until it is closed', async () => {
  hub.fail('get', '/nodes', 500);
  renderWithHub(
    hub,
    <>
      <Page />
      <HearsPage>
        <ShownOnPress>
          <ErrorState title="No answer" onRetry={retry} />
        </ShownOnPress>
      </HearsPage>
    </>,
  );
  expect(await screen.findByText('Did not load: computers')).toBeOnTheScreen();
  turn();
  await waitFor(() => expect(line()).not.toBeOnTheScreen());
  turn();
  expect(await screen.findByText('Did not load: computers')).toBeOnTheScreen();
});
