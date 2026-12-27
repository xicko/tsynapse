import { act, fireEvent, screen } from '@testing-library/react-native';
import { TextField } from '@tsynapse/ui';
import { useState } from 'react';

import { useWaitingStore } from '@/features/notes/waiting/waiting-store';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { lastSocket } from '@/testing/fake-socket';
import { renderWithHub } from '@/testing/render-with-hub';

import { AppUpdateWatch } from './app-update-watch';

jest.mock('./own-release', () => ({ ownRelease: () => '2026-12-22-0123456789ab' }));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const appState = installFakeAppState();
const own = '2026-12-22-0123456789ab';
const hear = (release: string | undefined) =>
  act(() => lastSocket().receiveEvent('ready', release === undefined ? undefined : { release }));

beforeEach(resetPhone);

test('a hub with another release makes the phone look', () => {
  renderWithHub(hub, <AppUpdateWatch />);
  hear(own);
  hear(undefined);
  expect(phone.updateCalls).toEqual([]);
  hear('2026-12-23-ba9876543210');
  expect(phone.updateCalls).toEqual(['look']);
});

function NameField() {
  const [name, setName] = useState('');
  return <TextField label="Name" value={name} onChangeText={setName} />;
}

test('a page that is gone holds nothing back', () => {
  hub.reachable = false;
  const { unmount } = renderWithHub(hub, <AppUpdateWatch />);
  act(() => useWaitingStore.getState().add(hub.url, 'a note that waits'));
  expect(phone.unfinishedWork).toBe(true);
  unmount();
  expect(phone.unfinishedWork).toBe(false);
  act(() => useWaitingStore.setState({ notes: [] }));
});

test('the phone knows what an update would throw away', () => {
  renderWithHub(
    hub,
    <>
      <AppUpdateWatch />
      <NameField />
    </>,
  );
  const typeName = (name: string) => fireEvent.changeText(screen.getByLabelText('Name'), name);
  expect(phone.unfinishedWork).toBe(false);
  typeName('half a name');
  appState.change('background');
  expect(phone.unfinishedWork).toBe(true);
  typeName('');
  appState.change('active');
  expect(phone.unfinishedWork).toBe(false);
  typeName('half a name');
  appState.openShade();
  expect(phone.unfinishedWork).toBe(true);
  typeName('');
  appState.openShade();
  expect(phone.unfinishedWork).toBe(false);
  hub.reachable = false;
  act(() => useWaitingStore.getState().add(hub.url, 'a note that waits'));
  expect(phone.unfinishedWork).toBe(true);
  act(() => useWaitingStore.setState({ notes: [] }));
  expect(phone.unfinishedWork).toBe(false);
});
