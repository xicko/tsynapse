import type { AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

let mockHasKeys = true;
jest.mock('./has-keys', () => ({ useHasKeys: () => mockHasKeys }));

const agents = installFakeAgents();
const { hub } = agents;
const messagesPath = '/agent-sessions/{sessionId}/messages';

const field = () => screen.getByLabelText('Message to the agent');
const sent = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path.endsWith('/messages'))
    .map(({ body }) => body);

async function typeIn(text: string, fields: Partial<AgentSession> = {}) {
  const session = agents.session(fields);
  await agents.open(`/agents/${session.id}`);
  hub.answer('post', messagesPath, { queued: false });
  fireEvent.changeText(await screen.findByLabelText('Message to the agent'), text);
}

function offer(...offers: string[]) {
  agents.known.providers = {
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.1.0',
        directories: ['/home/me/projects'],
        offers,
      },
    ],
    problems: [],
  };
}

beforeEach(() => offer('queue'));

function press(key: string, held: object = {}) {
  const preventDefault = jest.fn();
  fireEvent(field(), 'keyPress', { nativeEvent: { key, ...held }, preventDefault });
  return preventDefault.mock.calls.length > 0;
}

describe('at a keyboard', () => {
  beforeEach(() => {
    mockHasKeys = true;
  });

  test('Enter sends, and with Shift it begins a new line', async () => {
    await typeIn('Then the checkout');
    expect(press('Enter', { shiftKey: true })).toBe(false);
    expect(press('Enter', { isComposing: true })).toBe(false);
    expect(sent()).toEqual([]);
    expect(press('Enter')).toBe(true);
    await waitFor(() => expect(sent()).toEqual([{ text: 'Then the checkout' }]));
  });

  test('with Alt it waits for the end of the turn', async () => {
    await typeIn('Then the checkout');
    expect(press('Enter', { altKey: true })).toBe(true);
    await waitFor(() =>
      expect(sent()).toEqual([{ text: 'Then the checkout', when: 'after_turn' }]),
    );
  });

  test('nothing is sent from an empty field', async () => {
    await typeIn('');
    expect(press('Enter')).toBe(true);
    await agents.wait(500);
    expect(sent()).toEqual([]);
  });
});

test('on a phone Enter stays a new line', async () => {
  mockHasKeys = false;
  await typeIn('Then the checkout');
  expect(press('Enter')).toBe(false);
  await agents.wait(500);
  expect(sent()).toEqual([]);
});
