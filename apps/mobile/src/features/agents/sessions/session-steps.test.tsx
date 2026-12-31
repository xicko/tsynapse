import type { AgentChange, AgentEvent, AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { StateRing, tamaguiConfig } from '@tsynapse/ui';
import { setStringAsync } from 'expo-clipboard';
import type { ComponentProps } from 'react';

import { paintedText } from '@/testing/painted-text';
import { useThemeStore } from '@/theme/theme-store';

import { installFakeAgents } from '../testing/fake-agents';
import { useUnfoldedStore } from '../text/unfolded-store';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const agents = installFakeAgents();
const { hub } = agents;

type More = Partial<AgentEvent>;

const started = (call: string, action: AgentEvent['action'], about: string, more: More = {}) =>
  ({
    kind: 'tool',
    tool: 'Bash',
    detail: `command: ${about}`,
    call,
    action,
    about,
    ...more,
  }) as More;
const ended = (call: string, action: AgentEvent['action'], about: string, more: More = {}) =>
  ({ kind: 'result', tool: 'Bash', text: 'fine', call, action, about, ...more }) as More;

const change: AgentChange = {
  kind: 'change',
  path: 'src/a.ts',
  added: 2,
  removed: 1,
  diff: '@@ -4,2 +4,3 @@\n same\n-old\n+new\n+n\u200Bewer',
  omitted: 7,
};

async function show(session: AgentSession, ...events: More[]) {
  agents.write(session, ...events);
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('The start of the session');
}

const stepRing = 16;
const row = (name: RegExp) => screen.getByRole('button', { name });

describe('what an agent did', () => {
  test('one tool is one row that opens to its output', async () => {
    await show(agents.session(), started('a', 'run', 'make test'), ended('a', 'run', 'make test'));
    const only = row(/Ran make test/);
    expect(only).toBeCollapsed();
    expect(screen.queryByText('fine')).toBeNull();
    fireEvent.press(only);
    expect(row(/Ran make test/)).toBeExpanded();
    expect(screen.getByText('fine')).toBeOnTheScreen();
    expect(screen.queryByText('command: make test')).toBeNull();
  });

  test('what a step answered can be copied, and the button says so', async () => {
    await show(agents.session(), started('a', 'run', 'make test'), ended('a', 'run', 'make test'));
    fireEvent.press(row(/Ran make test/));
    fireEvent.press(row(/^Copy the result$/));
    expect(await screen.findByRole('button', { name: 'Copied' })).toBeOnTheScreen();
    expect(setStringAsync).toHaveBeenLastCalledWith('fine');
  });

  test('the tools of tsynapse say what they do and with whom', async () => {
    const steps = [
      ['start_worker', 'fix', 'Started the worker fix'],
      ['message_worker', 'fix', 'Wrote to fix'],
      ['name_work', 'the cart', 'Said what it works on: the cart'],
      ['list_workers', '', 'Looked at the workers'],
      ['wait_for_workers', '', 'Waited for the workers'],
      ['wake_device', 'attic', 'Woke attic'],
      ['send_file', 'out/report.pdf', 'Sent out/report.pdf'],
      ['read_notifications', 'attic', 'Read notifications of attic'],
      ['run_command', 'make test', 'Ran on another computer: make test'],
      ['mock_location', 'pocket', 'Set a mock location on pocket'],
      ['propose_rule', '', 'Suggested a rule'],
    ] as const;
    await show(
      agents.session({ state: 'idle' }),
      ...steps.map(([name, about], index) => ({
        ...ended(name, 'other', about),
        tool: index % 2 === 0 ? `mcp__tsynapse__${name}` : `tsynapse.${name}`,
      })),
    );
    fireEvent.press(row(/^Used 11 other tools/));
    for (const [, , title] of steps) expect(row(new RegExp(title))).toBeOnTheScreen();
  });

  test('a worker that waits for the owner is not called started', async () => {
    const text =
      'The owner has to allow workers of this project on attic first, and is asked now. The start waits in the hub, so do not start this worker again.';
    const tool = 'mcp__tsynapse__start_worker';
    await show(agents.session(), { ...ended('a', 'other', 'fix', { text }), tool });
    expect(row(/Wants to start the worker fix/)).toBeOnTheScreen();
  });

  test('rows that follow each other are one, and a failure is seen without opening it', async () => {
    await show(
      agents.session({ state: 'idle' }),
      started('a', 'run', 'make test'),
      ended('a', 'run', 'make test', { text: 'Exit code 2\nbroken', detail: 'failed' }),
      started('b', 'read', 'src/a.ts'),
      ended('b', 'read', 'src/a.ts'),
      started('c', 'edit', 'src/a.ts'),
      ended('c', 'edit', 'src/a.ts', { changes: [change] }),
      { kind: 'message', text: 'Done.' },
    );
    const group = row(/Ran 1 command, changed 1 file, read 1 file/);
    expect(within(group).getByText('1 failed')).toBeOnTheScreen();
    expect(screen.getByText(/Ran\s+make test/)).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: /Changed src/ })).toBeNull();
    fireEvent.press(group);
    expect(within(row(/Ran make test/)).getByText('Failed')).toBeOnTheScreen();
    fireEvent.press(row(/Changed src\/a\.ts/));
    expect(screen.getByLabelText('2 lines added')).toHaveTextContent('+2');
    expect(screen.getByLabelText('1 line removed')).toHaveTextContent('−1');
    expect(screen.getByText('Line 4')).toBeOnTheScreen();
    expect(screen.getByText('− old')).toBeOnTheScreen();
    expect(screen.getByText('+ new\n+ n\\u{200B}ewer')).toBeOnTheScreen();
    expect(screen.getByText(/^7 more lines in this change/)).toBeOnTheScreen();
  });

  test('shows what runs now, and folds it away when the agent answers', async () => {
    const session = agents.session();
    await show(
      session,
      started('a', 'run', 'make one'),
      ended('a', 'run', 'make one'),
      started('b', 'run', 'make two'),
    );
    await hub.connect();
    expect(screen.getByText(/Running\s+make two/)).toBeOnTheScreen();
    agents.write(session, ended('b', 'run', 'make two'), { kind: 'message', text: 'Ready' });
    agents.announceEvents(session);
    expect(await screen.findByText('Ready')).toBeOnTheScreen();
    await agents.wait(1_000);
    expect(screen.queryByText(/make two/)).toBeNull();
    expect(row(/Ran 2 commands/)).toBeOnTheScreen();
  });

  test('a step is one row from its start to its end, with a ring only while it runs', async () => {
    const rings = () =>
      within(screen.getByTestId('timeline'))
        .UNSAFE_queryAllByType(StateRing)
        .map(({ props }): Partial<ComponentProps<typeof StateRing>> => props)
        .filter(({ size }) => size === stepRing)
        .map(({ state }) => state);
    const session = agents.session();
    await show(session, started('a', 'run', 'make one'));
    await hub.connect();
    expect(rings()).toEqual(['working']);
    expect(screen.queryByRole('button', { name: /make one/ })).toBeNull();
    agents.write(session, ended('a', 'run', 'make one'));
    agents.announceEvents(session);
    await waitFor(() => expect(row(/Ran make one/)).toBeOnTheScreen());
    await waitFor(() => expect(rings()).toHaveLength(0));
    agents.write(session, started('b', 'run', 'make two'));
    agents.announceEvents(session);
    await waitFor(() => expect(row(/Ran 1 command/)).toBeOnTheScreen());
    await waitFor(() => expect(rings()).toEqual(['working']));
    agents.write(session, ended('b', 'run', 'make two', { detail: 'failed' }));
    agents.write(session, { kind: 'message', text: 'Ready' });
    agents.announceEvents(session);
    await waitFor(() => expect(rings()).toHaveLength(0));
    expect(within(row(/Ran 1 command/)).getByText('1 failed')).toBeOnTheScreen();
  });

  test('a row that is open stays open when a second one joins it', async () => {
    const session = agents.session();
    await show(session, started('a', 'run', 'make one'), ended('a', 'run', 'make one'));
    await hub.connect();
    fireEvent.press(row(/Ran make one/));
    agents.write(session, started('b', 'run', 'make two'));
    agents.announceEvents(session);
    await waitFor(() => expect(row(/Ran \d commands?/)).toBeExpanded());
    expect(screen.getByText('fine')).toBeOnTheScreen();
  });

  test('long output is asked for when the step is opened, and again after a failure', async () => {
    const session = agents.session();
    const output = { text: 'the start', shortened: true };
    await show(session, started('a', 'run', 'make one'), ended('a', 'run', 'make one', output));
    const reads = () => hub.requests.filter(({ query }) => query['steps'] === 'whole');
    expect(reads()).toHaveLength(0);
    hub.fail('get', '/agent-sessions/{sessionId}/events', 422, { detail: 'no' });
    fireEvent.press(row(/Ran make one/));
    expect(screen.getByText('the start')).toBeOnTheScreen();
    expect(await screen.findByText('Could not load the rest.')).toBeOnTheScreen();
    const [, stored] = agents.known.events.get(session.id) ?? [];
    hub.answer('get', '/agent-sessions/{sessionId}/events', () => ({
      items: stored ? [{ ...stored, text: 'the start and the end', shortened: false }] : [],
    }));
    fireEvent.press(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('the start and the end')).toBeOnTheScreen();
    expect(reads().at(-1)?.query).toMatchObject({ after: '1', limit: '1' });
  });

  test('says how much of an old output is gone', async () => {
    const session = agents.session();
    const output = { text: 'the start\n…\nthe end', leftOut: 12_288 };
    await show(session, started('a', 'run', 'make one'), ended('a', 'run', 'make one', output));
    fireEvent.press(row(/Ran make one/));
    expect(
      screen.getByText('12,288 characters in the middle were removed because of their age'),
    ).toBeOnTheScreen();
  });

  test('says which tool waits for a yes, and keeps who gave it', async () => {
    const session = agents.session({ state: 'waiting' });
    const asked = {
      kind: 'state',
      text: 'waiting',
      tool: 'Bash',
      detail: 'waiting for an answer',
    } as const;
    await show(session, started('a', 'run', 'rm -rf build'), asked);
    await hub.connect();
    expect(row(/Wants to run rm -rf build/)).toHaveTextContent(/Waits for you/);
    const allowed = {
      kind: 'state',
      text: 'working',
      tool: 'Bash',
      detail: 'allowed from phone',
    } as const;
    agents.write(session, allowed, ended('a', 'run', 'rm -rf build'));
    agents.announceEvents(session);
    await waitFor(() => expect(row(/Ran rm -rf build/)).toBeOnTheScreen());
    expect(screen.getByText(/^Bash: allowed from phone · /)).toBeOnTheScreen();
    fireEvent.press(row(/Ran rm -rf build/));
    expect(screen.getAllByText(/^Bash: allowed from phone · /)).toHaveLength(1);
  });

  test('keeps each answer in sight below a folded group, but not what a rule allowed', async () => {
    const note = (text: string, detail: string) =>
      ({ kind: 'state', text, tool: 'Bash', detail }) as const;
    await show(
      agents.session({ state: 'idle' }),
      started('a', 'run', 'make'),
      note('waiting', 'waiting for an answer'),
      note('working', 'denied from phone: use pnpm'),
      ended('a', 'run', 'make'),
      started('b', 'run', 'ls'),
      note('working', 'always allowed from phone'),
      ended('b', 'run', 'ls'),
    );
    expect(row(/Ran 2 commands/)).toBeCollapsed();
    expect(screen.getByText(/^Bash: denied from phone: use pnpm · /)).toBeOnTheScreen();
    expect(screen.queryByText(/always allowed/)).toBeNull();
    expect(screen.queryByText(/waiting for an answer/)).toBeNull();
  });

  test('says below a group which of its tools waits', async () => {
    const asked = { tool: 'Bash', detail: 'waiting for an answer' };
    await show(
      agents.session({ state: 'waiting' }),
      started('a', 'run', 'make'),
      ended('a', 'run', 'make'),
      started('b', 'run', 'rm -rf build'),
      { kind: 'state', text: 'waiting', ...asked },
    );
    expect(row(/Ran 1 command/)).toBeCollapsed();
    expect(screen.getByText(/Wants to run\s+rm -rf build/)).toBeOnTheScreen();
  });

  test('a tool without an end says so', async () => {
    await show(agents.session({ state: 'stopped' }), started('a', 'run', 'make'), {
      kind: 'state',
      text: 'stopped',
    });
    expect(screen.getByText(/^Started to run\s+make$/)).toBeOnTheScreen();
    expect(screen.getByText('No result')).toBeOnTheScreen();
  });

  test('keeps the rows of an earlier page apart, and shows a long group in parts', async () => {
    const session = agents.session({ state: 'idle' });
    const many = Array.from({ length: 125 }, (_, index) => {
      const about = `part ${index.toString()}`;
      return [started(about, 'run', about), ended(about, 'run', about)];
    });
    agents.write(session, ...many.flat());
    await agents.open(`/agents/${session.id}`);
    fireEvent.press(await screen.findByRole('button', { name: /Ran 25 commands/ }));
    fireEvent.press(row(/^Show earlier$/));
    fireEvent.press(await screen.findByRole('button', { name: /Ran 100 commands/ }));
    expect(row(/Ran 25 commands/)).toBeExpanded();
    expect(screen.getAllByRole('button', { name: /Ran part/ })).toHaveLength(25 + 40);
    fireEvent.press(row(/^Show 40 more \(60 left\)$/));
    fireEvent.press(row(/^Show 20 more$/));
    expect(screen.getAllByRole('button', { name: /Ran part/ })).toHaveLength(125);
  });

  test('older events are joined and named as well', async () => {
    await show(
      agents.session({ state: 'idle' }),
      { kind: 'tool', tool: 'Bash', detail: 'command: make\ndescription: Build it' },
      { kind: 'result', tool: 'Bash', text: 'built' },
      { kind: 'message', text: 'Next' },
      { kind: 'result', tool: 'Read', text: 'content of a file' },
    );
    fireEvent.press(row(/Ran make/));
    expect(screen.getByText('command: make\ndescription: Build it')).toBeOnTheScreen();
    expect(screen.getByText('built')).toBeOnTheScreen();
    fireEvent.press(row(/Read a file/));
    expect(screen.getByText('content of a file')).toBeOnTheScreen();
  });

  test.each(['light', 'dark'] as const)('can be read in the %s theme', async (theme) => {
    act(() => useThemeStore.setState({ theme }));
    const session = agents.session({ state: 'idle' });
    const open = ['steps:1', '1', '3'].map((part) => `${session.id}:${part}`);
    useUnfoldedStore.setState({ unfolded: new Set(open) });
    await show(
      session,
      started('a', 'run', 'make'),
      ended('a', 'run', 'make', { detail: 'failed' }),
      started('b', 'edit', 'src/a.ts'),
      ended('b', 'edit', 'src/a.ts', { changes: [change] }),
    );
    const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'timeline');
    expect(texts.map(({ text }) => text)).toEqual(expect.arrayContaining(['− old', 'Failed']));
    expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
  });
});
