import type { Note } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { showToast, timeToAct } from '@tsynapse/ui';
import { useState } from 'react';
import { Pressable, Text } from 'react-native';

import { useDeleteNote, useNotes, useRemovedNotes } from '@/features/notes/notes-queries';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

const appState = installFakeAppState();
const hub = installFakeHub();
let stored: Note[] = [];

const written = (id: string): Note => ({
  id,
  body: `Note ${id}`,
  deviceId: 'phone',
  deviceName: 'phone.example.test',
  createdAt: '2026-01-02T03:04:05Z',
});

function Notes() {
  const { items = [] } = useNotes();
  const removed = useRemovedNotes();
  const remove = useDeleteNote();
  return items
    .filter(({ id }) => !removed.has(id))
    .map(({ id, body }) => (
      <Pressable key={id} role="button" aria-label={body} onPress={() => remove(id)}>
        <Text>{body}</Text>
      </Pressable>
    ));
}

function Pages() {
  const [isAway, setIsAway] = useState(false);
  return (
    <>
      <Pressable role="button" aria-label="Turn the page" onPress={() => setIsAway(!isAway)} />
      {isAway ? null : <Notes />}
    </>
  );
}

const note = (id: string) => screen.queryByRole('button', { name: `Note ${id}` });
const undo = () => screen.queryByRole('button', { name: 'Undo' });
const deleted = () =>
  hub.requests.filter(({ method }) => method === 'DELETE').map(({ path }) => path.slice(-1));

beforeEach(() => {
  jest.useFakeTimers();
  stored = [written('1'), written('2')];
  hub.answer('get', '/notes', () => ({ items: stored }));
  hub.respond('delete', '/notes/{noteId}', ({ path }) => {
    stored = stored.filter(({ id }) => !path.endsWith(id));
    return new Response(null, { status: 204 });
  });
});

afterEach(() => jest.useRealTimers());

async function press(name: string) {
  fireEvent.press(await screen.findByRole('button', { name }));
}

test('undo works also after the page was left', async () => {
  renderWithHub(hub, <Pages />);
  await press('Note 1');
  await press('Turn the page');
  await press('Undo');
  await press('Turn the page');
  await act(() => jest.advanceTimersByTimeAsync(2 * timeToAct));
  expect(note('1')).toBeOnTheScreen();
  expect(deleted()).toEqual([]);
});

test('leaving the app deletes at once and takes the offer to undo away', async () => {
  renderWithHub(hub, <Notes />);
  await press('Note 1');
  expect(undo()).toBeOnTheScreen();
  appState.change('background');
  await waitFor(() => expect(deleted()).toEqual(['1']));
  await waitFor(() => expect(undo()).not.toBeOnTheScreen());
  expect(note('1')).toBeNull();
  expect(note('2')).toBeOnTheScreen();
});

test('another message on the screen stays when the time to undo is over', async () => {
  renderWithHub(hub, <Notes />);
  await press('Note 1');
  await act(() => jest.advanceTimersByTimeAsync(timeToAct - 500));
  act(() => {
    showToast({ title: 'Something else' });
  });
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(deleted()).toEqual(['1']);
  expect(screen.getByText('Something else')).toBeOnTheScreen();
});

test('two presses on the same thing delete it once', async () => {
  renderWithHub(hub, <Notes />);
  const button = await screen.findByRole('button', { name: 'Note 1' });
  fireEvent.press(button);
  fireEvent.press(button);
  await press('Note 2');
  await act(() => jest.advanceTimersByTimeAsync(timeToAct));
  await waitFor(() => expect(deleted()).toEqual(['1', '2']));
});
