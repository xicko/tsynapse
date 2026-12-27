import type { AgentEvent } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { storage, storageKeys } from '@/storage/storage';

import { staysBeforeLoading } from '../sessions/steps/whole-step';
import { installFakeAgents } from '../testing/fake-agents';

import { afterShown, useShownWorkStore, type ShownWork } from './shown-work';

const agents = installFakeAgents();

const ran = (call: string, text: string, more: Partial<AgentEvent> = {}): Partial<AgentEvent>[] => [
  {
    kind: 'tool',
    tool: 'Bash',
    call,
    action: 'run',
    about: `make ${call}`,
    detail: `make ${call}`,
  },
  { kind: 'result', tool: 'Bash', call, action: 'run', text, ...more },
];

async function open(...events: Partial<AgentEvent>[]) {
  const session = agents.session({ state: 'idle' });
  agents.write(session, { kind: 'prompt', text: 'Build it' }, ...events);
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('The start of the session');
}

const show = (shown: ShownWork) => act(() => useShownWorkStore.getState().show(shown));

afterEach(() => show('steps'));

test('the choice in the details shows only the answers, and everything with its outputs', async () => {
  await open(...ran('one', 'first output'), ...ran('two', 'second output'), {
    kind: 'message',
    text: 'It is built.',
  });
  expect(screen.getByRole('button', { name: /Ran 2 commands/ })).toBeCollapsed();

  fireEvent.press(screen.getByRole('button', { name: /^Show the details/ }));
  fireEvent.press(await screen.findByRole('radio', { name: 'Answers' }));
  expect(screen.queryByRole('button', { name: /Ran/ })).toBeNull();
  expect(screen.getByText('It is built.')).toBeOnTheScreen();
  expect(storage.getString(storageKeys.agentsShownWork)).toBe('answers');

  fireEvent.press(screen.getByRole('radio', { name: 'Everything' }));
  expect(screen.getByText('first output')).toBeOnTheScreen();
  expect(screen.getByText('second output')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /Ran make one/ }));
  await waitFor(() => expect(screen.queryByText('first output')).not.toBeOnTheScreen());

  show('steps');
  expect(screen.getByRole('button', { name: /Ran 2 commands/ })).toBeCollapsed();
});

test('in everything a cut output is asked for once its row stayed on the screen', async () => {
  show('everything');
  await open(...ran('one', 'the beginning', { shortened: true }));
  const asked = () => agents.hub.requests.filter(({ query }) => query['steps'] === 'whole').length;
  expect(asked()).toBe(0);
  await waitFor(() => expect(asked()).toBe(1), { timeout: staysBeforeLoading * 10 });
});

test('a request beside another call of the same tool can be seen in the answers', async () => {
  show('answers');
  const call = { kind: 'tool', tool: 'Bash', action: 'run' } as const;
  await open(
    { ...call, call: 'one', about: 'make one' },
    { ...call, call: 'two', about: 'make two' },
    { kind: 'state', text: 'waiting', tool: 'Bash', detail: 'waiting for an answer' },
  );
  expect(screen.getByText(/^Bash: waiting for an answer/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /make/ })).toBeNull();
});

test('a link to a step shows it in the answers, and only this one', async () => {
  show('answers');
  const session = agents.session({ state: 'idle' });
  const steps = [...ran('one', 'first output'), ...ran('two', 'second output')];
  agents.write(session, { kind: 'prompt', text: 'Build it' }, ...steps, { text: 'It is built.' });
  await agents.open(`/agents/${session.id}?at=4`);
  expect(await screen.findByRole('button', { name: /Ran make two/ })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /make one/ })).toBeNull();
});

test('the key goes from one to the next and begins again', () => {
  const seen = [0, 1, 2].map(() => {
    const { value } = afterShown();
    show(value);
    return value;
  });
  expect(seen).toEqual(['everything', 'answers', 'steps']);
});
