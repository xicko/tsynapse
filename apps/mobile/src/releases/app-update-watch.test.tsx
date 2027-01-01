import { act, fireEvent, screen } from '@testing-library/react-native';
import { TextField } from '@tsynapse/ui';
import { useState } from 'react';

import { useWaitingStore } from '@/features/notes/waiting/waiting-store';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { AppUpdateWatch } from './app-update-watch';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const appState = installFakeAppState();
beforeEach(resetPhone);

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
