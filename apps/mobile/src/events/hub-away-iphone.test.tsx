import { act, screen } from '@testing-library/react-native';
import { SheetManager } from 'react-native-actions-sheet';

import { NodesScreen } from '@/features/nodes/nodes-screen';
import { ConnectionTitle } from '@/navigation/connection-title';
import { installFakeHub } from '@/testing/fake-hub';
import { changeNetwork, setNetwork } from '@/testing/fake-network';
import { FakeSocket } from '@/testing/fake-socket';
import {
  changeTailscaleCheck,
  setTailscaleCheck,
  tailscaleCheckListeners,
} from '@/testing/fake-tailscale-check';
import { renderWithHub } from '@/testing/render-with-hub';

import { ConnectionWatch } from './connection-watch';

const hub = installFakeHub();
const wait = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const patience = 5_000;
const throughExitNode = /goes through an exit node/;

beforeEach(() => {
  jest.useFakeTimers();
  hub.answer('get', '/nodes', { items: [] });
});
afterEach(() => jest.useRealTimers());

const open = () =>
  renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Computers</ConnectionTitle>
      <NodesScreen />
    </ConnectionWatch>,
  );

test('an iPhone names Tailscale that is off, and the page fills once it is on', async () => {
  setTailscaleCheck('NONE');
  hub.reachable = false;
  open();
  await wait(patience);
  expect(screen.getByText('Tailscale is off')).toBeOnTheScreen();
  expect(screen.getByText(/Turn it on in its app/)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: /^Tailscale is off/ })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Connect' })).toBeNull();

  hub.reachable = true;
  const attempts = FakeSocket.opened.length;
  await changeTailscaleCheck('SPLIT_TUNNEL');
  expect(FakeSocket.opened).toHaveLength(attempts + 1);
  await hub.connect();
  await wait(100);
  expect(screen.getByText('No computers yet')).toBeOnTheScreen();
  expect(screen.queryByText('Tailscale is off')).toBeNull();
});

test('without a network it is not Tailscale that is blamed, until the network is back', async () => {
  hub.reachable = false;
  setTailscaleCheck('SPLIT_TUNNEL');
  open();
  await wait(patience);
  expect(screen.getByText('The hub cannot be reached')).toBeOnTheScreen();
  changeNetwork('NONE');
  await changeTailscaleCheck('NONE');
  await wait(patience);
  expect(screen.getByText('You are offline')).toBeOnTheScreen();
  expect(screen.queryByText('Tailscale is off')).toBeNull();
  changeNetwork('WIFI');
  await wait(100);
  expect(screen.getByText('Tailscale is off')).toBeOnTheScreen();
});

test('Tailscale is not blamed when its change is told before that of the network', async () => {
  hub.reachable = false;
  setTailscaleCheck('SPLIT_TUNNEL');
  open();
  await wait(patience);
  setNetwork('NONE');
  await changeTailscaleCheck('NONE');
  expect(screen.queryByText('Tailscale is off')).toBeNull();
});

test('before the first answer of the system nothing is said about Tailscale', async () => {
  hub.reachable = false;
  open();
  await wait(patience);
  expect(screen.queryByText('Tailscale is off')).toBeNull();
  expect(screen.getByText(/Check that Tailscale is on here, and that/)).toBeOnTheScreen();
  await changeTailscaleCheck('SPLIT_TUNNEL');
  expect(screen.queryByText(/Tailscale is on here/)).toBeNull();
  expect(screen.getByText(/Check that the computer that runs it is on/)).toBeOnTheScreen();
});

test('an answer that came too late changes nothing', async () => {
  hub.reachable = false;
  open();
  await changeTailscaleCheck('NONE', 'SPLIT_TUNNEL');
  await wait(patience);
  expect(screen.queryByText('Tailscale is off')).toBeNull();
});

test('the page of the connection tells of an exit node for as long as it is used', async () => {
  setTailscaleCheck('EXIT_NODE');
  const view = open();
  await hub.connect();
  act(() => void SheetManager.show('connection-sheet'));
  await wait(1_000);
  expect(screen.getByText(throughExitNode)).toBeOnTheScreen();
  await changeTailscaleCheck('SPLIT_TUNNEL');
  await wait(1_000);
  expect(screen.queryByText(throughExitNode)).toBeNull();
  view.unmount();
  expect(tailscaleCheckListeners()).toBe(0);
});
