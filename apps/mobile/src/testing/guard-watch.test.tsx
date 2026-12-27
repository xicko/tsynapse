import { fireEvent, screen } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';
import { act } from 'react';

import { installFakeHub } from './fake-hub';
import { renderWithHub } from './render-with-hub';
import { sheetToClose } from './sheet-to-close';

const hub = installFakeHub();
const question = {
  title: 'Delete it?',
  message: 'It is gone then.',
  confirmLabel: 'Delete',
  icon: 'delete',
  because: 'lost',
} as const;

const send = (method: string, path: string) =>
  hub.fetch(new Request(`${hub.url}/api/v1${path}`, { method }));

async function answer(name: 'Delete' | 'Cancel') {
  act(() => void confirm(question));
  fireEvent.press(await screen.findByRole('button', { name }));
  await sheetToClose(question.title);
}

test('finds what is deleted or ended without its guard', async () => {
  await send('DELETE', '/notes/1');
  await send('POST', '/agent-sessions/1/stop');
  await send('DELETE', '/devices/phone/ring');
  await send('GET', '/notes');
  expect(hub.guards.take()).toEqual([
    'DELETE /notes/{noteId} was sent without its undo',
    'POST /agent-sessions/{sessionId}/stop was sent without its question',
  ]);
});

test('only a yes counts as an answer', async () => {
  renderWithHub(hub, <></>);
  await answer('Cancel');
  await send('DELETE', '/jobs/1');
  expect(hub.guards.take()).toEqual(['DELETE /jobs/{jobId} was sent without its question']);
  await answer('Delete');
  await send('DELETE', '/jobs/1');
  expect(hub.guards.take()).toEqual([]);
});
