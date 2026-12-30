import type { AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { savedDrafts } from '@/drafts/draft-store';
import { installFakeAppState } from '@/testing/fake-app-state';
import { createGate } from '@/testing/gate';

import { sessionHref } from '../agent-routes';
import { useSeenStore } from '../overview/seen-store';
import { installFakeAgents } from '../testing/fake-agents';

import { catchUpSize, earlierSize, keptEvents, mostEvents, openingSize } from './timeline';
import type { TimelineRow } from './timeline-rows';

const agents = installFakeAgents();
const appState = installFakeAppState();
const { hub } = agents;

const eventsPath = '/agent-sessions/{sessionId}/events';
const openSession = (id: string) => agents.open(`/agents/${id}`);
const timeline = () => screen.getByTestId('timeline');

function sequences(): readonly (number | 'news')[] {
  const { data } = timeline().props as { data: readonly TimelineRow[] };
  return data.flatMap<number | 'news'>((row) =>
    row.kind === 'news' ? [row.kind] : row.events.map(({ sequence }) => sequence),
  );
}

function range(first: number, last: number): readonly number[] {
  return Array.from({ length: last - first + 1 }, (_, index) => first + index);
}

function scrollTo(offset: number, content = 5_000) {
  const contentOffset = { x: 0, y: offset };
  const layoutMeasurement = { width: 390, height: 600 };
  const contentSize = { width: 390, height: content };
  fireEvent.scroll(timeline(), { nativeEvent: { contentOffset, layoutMeasurement, contentSize } });
}

function askedRanges(): readonly string[] {
  return hub.requests
    .filter(({ path }) => path.endsWith('/events'))
    .map(({ query }) => `${query['after']}+${query['limit']}`);
}

describe('a long session', () => {
  test('opens at its end without reading the thousands of events before', async () => {
    const session = agents.session();
    agents.writeMany(session, 6_000);
    await openSession(session.id);
    expect(await screen.findByText('event 6000')).toBeOnTheScreen();
    expect(sequences()).toEqual(range(6_000 - openingSize + 1, 6_000));
    expect(askedRanges()).toEqual([`${6_000 - openingSize}+${catchUpSize}`]);
  });

  test('loads what happened before on the way up, once, without gaps or doubles', async () => {
    const session = agents.session();
    agents.writeMany(session, 1_000);
    await openSession(session.id);
    await screen.findByText('event 1000');
    const asked = askedRanges().length;
    scrollTo(4_400);
    scrollTo(300);
    scrollTo(200);
    scrollTo(100);
    await waitFor(() => expect(sequences()).toHaveLength(openingSize + earlierSize));
    expect(sequences()).toEqual(range(1_000 - openingSize - earlierSize + 1, 1_000));
    expect(askedRanges()).toHaveLength(asked + 1);
    scrollTo(3_000);
    scrollTo(100);
    await waitFor(() => expect(sequences()).toHaveLength(openingSize + 2 * earlierSize));
    expect(sequences()).toEqual(range(1_000 - openingSize - 2 * earlierSize + 1, 1_000));
  });

  test('reaches its start and then offers nothing more', async () => {
    const session = agents.session();
    agents.writeMany(session, openingSize + 30);
    await openSession(session.id);
    fireEvent.press(await screen.findByRole('button', { name: 'Show earlier' }));
    expect(await screen.findByText('The start of the session')).toBeOnTheScreen();
    expect(sequences()).toEqual(range(1, openingSize + 30));
    expect(askedRanges().at(-1)).toBe('0+30');
    expect(screen.queryByRole('button', { name: 'Show earlier' })).toBeNull();
  });

  test('says when the earlier events do not load and tries again on request', async () => {
    const session = agents.session();
    agents.writeMany(session, 300);
    await openSession(session.id);
    await screen.findByText('event 300');
    hub.fail('get', eventsPath, 422, { detail: 'no' });
    fireEvent.press(screen.getByRole('button', { name: 'Show earlier' }));
    expect(await screen.findByText('Could not load what happened before.')).toBeOnTheScreen();
    expect(screen.getByText('event 300')).toBeOnTheScreen();
    const asked = askedRanges().length;
    scrollTo(300);
    scrollTo(100);
    await agents.wait(1_000);
    expect(askedRanges()).toHaveLength(asked);
  });

  test('a session without events says so', async () => {
    const session = agents.session({ state: 'starting' });
    await openSession(session.id);
    expect(await screen.findByText('The start of the session')).toBeOnTheScreen();
    expect(sequences()).toEqual([]);
  });
});

describe('following a session', () => {
  test('every row stays attached, or Android holds the wrong one still while an answer grows', async () => {
    const session = agents.session();
    agents.writeMany(session, 6);
    await openSession(session.id);
    await screen.findByText('event 6');
    expect(timeline().props).toMatchObject({ removeClippedSubviews: false });
  });

  test('a turn that was stopped says so in a sentence', async () => {
    const session = agents.session();
    agents.write(session, { kind: 'state', text: 'idle', detail: 'the turn was stopped' });
    await openSession(session.id);
    expect(await screen.findByText(/^The turn was stopped · /)).toBeOnTheScreen();
  });

  test('new events appear as they happen and are asked for from the last known one', async () => {
    const session = agents.session();
    agents.writeMany(session, 6);
    await openSession(session.id);
    await screen.findByText('event 6');
    await hub.connect();
    agents.write(session, { text: 'the tests pass now' });
    agents.announceEvents(session);
    expect(await screen.findByText('the tests pass now')).toBeOnTheScreen();
    expect(askedRanges().at(-1)).toBe(`6+${catchUpSize}`);
    expect(sequences()).toEqual(range(1, 7));
  });

  test('a burst of events while one read is on its way ends complete and in order', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    const slow = createGate();
    hub.answer('get', eventsPath, async ({ query }) => {
      const after = Number(query['after']);
      const items = (agents.known.events.get(session.id) ?? []).slice(after, after + 500);
      await slow.pass();
      return { items };
    });
    for (let burst = 0; burst < 20; burst += 1) {
      agents.writeMany(session, 3);
      agents.announceEvents(session);
    }
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    slow.open();
    await waitFor(() => expect(sequences()).toEqual(range(11, 120)));
    expect(askedRanges().length).toBeLessThan(8);
  });

  test('reconnecting in the middle of a session catches up over several pages', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    hub.disconnect();
    agents.writeMany(session, 2 * catchUpSize + 40);
    await agents.wait(5_000);
    await hub.connect();
    await waitFor(() => expect(sequences().at(-1)).toBe(60 + 2 * catchUpSize + 40));
    const first = 60 + 2 * catchUpSize - keptEvents + 1;
    expect(sequences()).toEqual(range(first, 60 + 2 * catchUpSize + 40));
  });

  test('a page that fails in the middle of catching up leaves no gap', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    const asked = askedRanges().length;
    agents.writeMany(session, 2 * catchUpSize);
    let failures = 0;
    hub.answer('get', eventsPath, ({ query }) => {
      const after = Number(query['after']);
      if (after === 60 + catchUpSize && failures === 0) {
        failures += 1;
        throw new TypeError('Network request failed');
      }
      const events = agents.known.events.get(session.id) ?? [];
      return { items: events.slice(after, after + Number(query['limit'])) };
    });
    agents.announceEvents(session);
    await waitFor(() => expect(sequences().at(-1)).toBe(60 + 2 * catchUpSize));
    expect(sequences()).toEqual(range(60 + 2 * catchUpSize - keptEvents + 1, 60 + 2 * catchUpSize));
    expect(failures).toBe(1);
    const twice = `${60 + catchUpSize}+${catchUpSize}`;
    expect(askedRanges().slice(asked, asked + 3)).toEqual([`60+${catchUpSize}`, twice, twice]);
  });

  test('coming back from the background catches up', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    appState.change('background');
    agents.writeMany(session, 75);
    await agents.wait(600_000);
    expect(sequences()).toEqual(range(11, 60));
    appState.change('active');
    await hub.connect();
    await waitFor(() => expect(sequences()).toEqual(range(11, 135)));
  });

  test('still follows, more slowly, while the events do not arrive', async () => {
    const session = agents.session();
    agents.writeMany(session, 5);
    await openSession(session.id);
    await screen.findByText('event 5');
    agents.write(session, { text: 'found without an event' });
    await agents.wait(6_000);
    expect(await screen.findByText('found without an event')).toBeOnTheScreen();
  });

  test('keeps the place of a reader who scrolled up and counts what is new', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    expect(screen.queryByRole('button', { name: 'Latest' })).toBeNull();
    scrollTo(4_400);
    scrollTo(2_000);
    expect(screen.getByRole('button', { name: 'Latest' })).toBeOnTheScreen();
    agents.writeMany(session, 3);
    agents.announceEvents(session);
    fireEvent.press(await screen.findByRole('button', { name: '3 new' }));
    await waitFor(() =>
      expect(screen.queryByRole('button', { name: /new|Latest/ })).not.toBeOnTheScreen(),
    );
  });
});

describe('a session that never ends', () => {
  async function openAndFollow() {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    return session;
  }

  async function goOn(session: AgentSession, bursts: number) {
    for (let burst = 0; burst < bursts; burst += 1) {
      agents.writeMany(session, 400);
      agents.announceEvents(session);
      await agents.wait(1_000);
    }
  }

  test('keeps a limited number of events, without gaps up to the newest', async () => {
    const session = await openAndFollow();
    await goOn(session, 12);
    const [first = 0, last = 0] = [sequences()[0], sequences().at(-1)].map(Number);
    expect(last).toBe(60 + 12 * 400);
    expect(sequences()).toEqual(range(first, last));
    expect(sequences().length).toBeLessThan(mostEvents);
    expect(sequences().length).toBeGreaterThanOrEqual(keptEvents);
    fireEvent.press(screen.getByRole('button', { name: 'Show earlier' }));
    await waitFor(() => expect(sequences()).toEqual(range(first - earlierSize, last)));
  });

  test('waits with new events while the reader is far above, and then goes to the end', async () => {
    const session = await openAndFollow();
    scrollTo(4_400);
    scrollTo(2_000);
    await goOn(session, 6);
    const held = sequences();
    expect(held).toEqual(range(11, 10 + held.length));
    expect(held.length).toBeLessThan(mostEvents + catchUpSize);
    const asked = askedRanges().length;
    await goOn(session, 6);
    expect(sequences()).toEqual(held);
    expect(askedRanges()).toHaveLength(asked);
    fireEvent.press(screen.getByRole('button', { name: `${held.length - openingSize}+ new` }));
    await waitFor(() => expect(sequences().at(-1)).toBe(60 + 12 * 400));
    const first = Number(sequences()[0]);
    expect(sequences()).toEqual(range(first, 60 + 12 * 400));
    expect(sequences().length).toBeLessThan(mostEvents);
    expect(screen.queryByRole('button', { name: /new|Latest/ })).toBeNull();
  });

  test('opens at the end again after much was missed, instead of reading it all', async () => {
    const session = await openAndFollow();
    hub.disconnect();
    agents.writeMany(session, 30_000);
    const asked = askedRanges().length;
    await agents.wait(5_000);
    await hub.connect();
    await waitFor(() => expect(sequences()).toEqual(range(30_060 - openingSize + 1, 30_060)));
    expect(askedRanges().length - asked).toBeLessThan(5);
  });
});

describe('what the owner has seen', () => {
  const seen = (id: string) => useSeenStore.getState().byHub[hub.url]?.sequences[id];

  test('marks the end as seen only while it is on the screen', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    expect(seen(session.id)).toBe(60);
    scrollTo(4_400);
    scrollTo(2_000);
    agents.writeMany(session, 1);
    agents.announceEvents(session);
    await screen.findByRole('button', { name: '1 new' });
    expect(seen(session.id)).toBe(60);
    scrollTo(4_400);
    expect(seen(session.id)).toBe(61);
  });

  test('shows where the news start after a while away', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    act(() => useSeenStore.getState().look(hub.url, session.id, 57));
    await openSession(session.id);
    expect(await screen.findByText('Since you looked')).toBeOnTheScreen();
    expect(sequences()).toEqual([...range(11, 57), 'news', ...range(58, 60)]);
  });

  test.each([
    ['the hub announced the news', true],
    ['nothing announced the news', false],
  ])('shows it also for a session that was open a moment ago, when %s', async (_, announced) => {
    const session = agents.session();
    agents.writeMany(session, 60);
    await openSession(session.id);
    await screen.findByText('event 60');
    if (announced) await hub.connect();
    act(() => router.navigate('/agents'));
    await agents.wait(10_000);
    agents.writeMany(session, 5);
    if (announced) agents.announceEvents(session);
    act(() => router.navigate(sessionHref(session.id)));
    await waitFor(() => expect(sequences()).toEqual([...range(11, 60), 'news', ...range(61, 65)]));
    agents.writeMany(session, 1);
    if (announced) agents.announceEvents(session);
    await agents.wait(6_000);
    await waitFor(() => expect(sequences().at(-1)).toBe(66));
    expect(sequences().indexOf('news')).toBe(50);
  });

  test('draws no line when nothing happened in between', async () => {
    const session = agents.session();
    agents.writeMany(session, 60);
    act(() => useSeenStore.getState().look(hub.url, session.id, 60));
    await openSession(session.id);
    await screen.findByText('event 60');
    await hub.connect();
    agents.writeMany(session, 1);
    agents.announceEvents(session);
    await waitFor(() => expect(sequences()).toEqual(range(11, 61)));
  });
});

describe('what programs and people wrote', () => {
  test('is plain text with hidden characters made visible and long output folded', async () => {
    const session = agents.session();
    const output = range(1, 200)
      .map((line) => `line ${line}`)
      .join('\n');
    const written = '**bold** [link](https://example.com) pay\u200Bpal \u202Egnp.sh';
    const shown = '**bold** [link](https://example.com) pay\\u{200B}pal \\u{202E}gnp.sh';
    agents.write(
      session,
      { kind: 'prompt', text: written },
      { kind: 'error', text: written },
      { kind: 'tool', tool: 'Bash', detail: `command: ${written}` },
      { kind: 'result', tool: 'Bash', text: output, detail: 'failed' },
    );
    await openSession(session.id);
    expect(await screen.findAllByText(shown)).toHaveLength(3);
    fireEvent.press(screen.getByRole('button', { name: /^Tried to run/ }));
    expect(screen.queryByRole('link')).toBeNull();
    expect(screen.queryByText(/line 200/)).toBeNull();
    fireEvent.press(screen.getByRole('button', { name: 'Show 194 more lines' }));
    expect(screen.getByText(/line 200$/)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Show less' }));
    expect(screen.queryByText(/line 200/)).toBeNull();
  });

  test('is Markdown only in the answer of the agent', async () => {
    const session = agents.session();
    agents.write(session, { kind: 'message', text: '**bold** [link](https://example.com)' });
    await openSession(session.id);
    expect(await screen.findByText('bold link')).toBeOnTheScreen();
    expect(screen.getAllByRole('link')).toHaveLength(1);
  });
});

describe('talking to a session', () => {
  const messagePath = '/agent-sessions/{sessionId}/messages';
  const field = () => screen.getByLabelText('Message to the agent');
  const sendButton = () => screen.getByRole('button', { name: 'Send the message' });

  test('sends a message once and clears the field', async () => {
    const session = agents.session({ state: 'idle' });
    await openSession(session.id);
    const slow = createGate();
    hub.answer('post', messagePath, async () => {
      await slow.pass();
      return { queued: false };
    });
    await screen.findByLabelText('Message to the agent');
    expect(sendButton()).toBeDisabled();
    fireEvent.changeText(field(), '   ');
    expect(sendButton()).toBeDisabled();
    fireEvent.changeText(field(), 'Continue\nwith the rest');
    fireEvent.press(sendButton());
    fireEvent.press(sendButton());
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    slow.open();
    await waitFor(() => expect(field().props['value']).toBe(''));
    const sent = hub.requests.filter(({ method }) => method === 'POST');
    expect(sent.map(({ body }) => body)).toEqual([{ text: 'Continue\nwith the rest' }]);
  });

  test('has a typed message again after going back, for each session its own', async () => {
    const [one, other] = [agents.session(), agents.session()];
    const app = await openSession(one.id);
    fireEvent.changeText(await screen.findByLabelText('Message to the agent'), 'Half a thought');
    act(() => router.replace(sessionHref(other.id)));
    await waitFor(() => expect(app.getPathname()).toBe(`/agents/${other.id}`));
    expect((await screen.findByLabelText('Message to the agent')).props['value']).toBe('');
    act(() => router.replace(sessionHref(one.id)));
    await waitFor(() => expect(field().props['value']).toBe('Half a thought'));
  });

  test('forgets a message that arrived after the page was left', async () => {
    const [one, other] = [agents.session(), agents.session()];
    const slow = createGate();
    hub.answer('post', messagePath, async () => {
      await slow.pass();
      return { queued: false };
    });
    const app = await openSession(one.id);
    fireEvent.changeText(await screen.findByLabelText('Message to the agent'), 'Continue');
    fireEvent.press(sendButton());
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    act(() => router.replace(sessionHref(other.id)));
    await waitFor(() => expect(app.getPathname()).toBe(`/agents/${other.id}`));
    slow.open();
    await waitFor(() => expect(savedDrafts()).toEqual({}));
  });

  test('keeps the message and says why it did not arrive', async () => {
    const session = agents.session({ state: 'stopped' });
    hub.fail('post', messagePath, 409, { detail: 'this session cannot continue, start a new one' });
    await openSession(session.id);
    fireEvent.changeText(await screen.findByLabelText('Message to the agent'), 'Continue');
    fireEvent.press(sendButton());
    expect(await screen.findByText('Message: failed')).toBeOnTheScreen();
    expect(screen.getByText('this session cannot continue, start a new one')).toBeOnTheScreen();
    expect(field().props['value']).toBe('Continue');
  });

  test('does not claim a failure when the hub did not answer', async () => {
    const session = agents.session();
    await openSession(session.id);
    fireEvent.changeText(await screen.findByLabelText('Message to the agent'), 'Continue');
    hub.reachable = false;
    fireEvent.press(sendButton());
    expect(await screen.findByRole('button', { name: '1 waits for the hub' })).toBeOnTheScreen();
    expect(screen.queryByText('Message: not confirmed')).toBeNull();
  });

  test('says when the computer of a running session is away', async () => {
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    await openSession(agents.session().id);
    expect(await screen.findByText('desk is not connected')).toBeOnTheScreen();
  });

  test('a session that does not exist can be left', async () => {
    hub.fail('get', '/agent-sessions/{sessionId}', 404, {
      detail: 'the agent session does not exist',
    });
    const app = await openSession(agents.session().id);
    expect(await screen.findByText('the agent session does not exist')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Back' }));
    await waitFor(() => expect(app.getPathname()).toBe('/agents'));
  });
});

test('the way to a session is safe for any id', () => {
  expect(sessionHref('a/b')).toEqual({
    pathname: '/agents/[sessionId]',
    params: { sessionId: 'a/b' },
  });
});
