import type { Rule, RuleTrial } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { holdsTypedText } from '@tsynapse/ui';

import { useDraftStore } from '@/drafts/draft-store';
import { useAskBoxStore } from '@/features/agents/questions/ask-box-store';
import { computer } from '@/features/agents/testing/fake-agents';
import { JobsScreen } from '@/features/jobs/jobs-screen';
import { openPage as goTo } from '@/navigation/places';
import { openSheet } from '@/sheets/open-sheet';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createJob } from '@/testing/job-fixture';
import { undoRemoval, untilRemoved } from '@/testing/removal';
import { renderWithHub } from '@/testing/render-with-hub';
import { createRule, createRuleRun } from '@/testing/rule-fixture';
import { sheetToClose } from '@/testing/sheet-to-close';

import { RulePage } from './rule-screen';
import { makeRuleFrom } from './rule-start';

jest.mock('@/navigation/places', () => ({
  ...jest.requireActual<object>('@/navigation/places'),
  openPage: jest.fn(),
}));

const hub = installFakeHub();
let rules: Rule[] = [];

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) => fireEvent.press(button(name));
const pick = (role: 'radio' | 'checkbox', name: string) =>
  fireEvent.press(screen.getByRole(role, { name }));
const bodies = (method: string) =>
  hub.requests.filter((request) => request.method === method).map(({ body }) => body);

async function chooseProblem(name: string) {
  fireEvent.press(await screen.findByRole('button', { name: /^Which problem, / }));
  fireEvent.press(await screen.findByRole('radio', { name }));
  await sheetToClose('Any problem');
}

beforeEach(() => {
  jest.useFakeTimers();
  rules = [createRule()];
  hub.answer('get', '/rules', () => ({ items: rules }));
  hub.answer('get', '/rules/{ruleId}', () => rules[0] ?? createRule());
  hub.answer('get', '/rules/{ruleId}/runs', { items: [] });
  hub.answer('post', '/rules', ({ body }) => {
    const made = createRule({ ...(body as Partial<Rule>), id: 'new' });
    rules = [...rules, made];
    return made;
  });
  hub.answer('patch', '/rules/{ruleId}', ({ body }) => {
    rules = rules.map((rule) => ({ ...rule, ...(body as Partial<Rule>) }));
    return rules[0] ?? createRule();
  });
  hub.answer('delete', '/rules/{ruleId}', () => {
    rules = [];
    return undefined;
  });
  hub.answer('get', '/jobs', { items: [createJob({ id: 'report', name: 'Report' })] });
  hub.answer('get', '/problems', {
    items: [],
    kinds: [{ kind: 'computer-disk', label: 'The disk of a computer is full', muted: false }],
  });
  hub.answer('get', '/tags', { items: [] });
  hub.answer('get', '/message-computers', {
    items: [{ deviceId: 'desk', readAt: '2026-12-26T00:00:00Z' }],
  });
  hub.answer('get', '/nodes', {
    items: [computer('desk', { capabilities: [] }), computer('server')],
  });
  hub.answer('get', '/devices', {
    items: [
      createDevice({
        id: 'phone',
        displayName: 'phone',
        os: 'android',
        facts: { kind: 'phone', appVersion: 'test' },
      }),
      createDevice({ id: 'desk', displayName: 'desk', os: 'linux' }),
      createDevice({ id: 'server', displayName: 'server', os: 'linux', hostsHub: true }),
    ],
  });
});

afterEach(() => jest.useRealTimers());

async function openRules() {
  renderWithHub(hub, <JobsScreen />);
  fireEvent.press(await screen.findByRole('tab', { name: 'Rules' }));
}

test('the list says what each rule does and when it last ran', async () => {
  const hourAgo = new Date(Date.now() - 3_600_000).toISOString();
  rules = [
    createRule({ lastRanAt: hourAgo, lastRun: createRuleRun({ at: hourAgo }) }),
    createRule({
      id: 'often',
      name: 'Often',
      lastRanAt: hourAgo,
      lastRun: createRuleRun({ state: 'skipped', at: hourAgo, message: 'It ran too often' }),
    }),
    createRule({
      id: 'broken',
      name: 'Broken',
      lastRun: createRuleRun({ state: 'failed', message: 'No other node is connected' }),
    }),
  ];
  await openRules();
  expect(
    await screen.findByText('When phone comes home, wake desk · ran 1 h ago'),
  ).toBeOnTheScreen();
  expect(
    screen.getByText('When phone comes home, wake desk · not run 1 h ago: It ran too often'),
  ).toBeOnTheScreen();
  expect(screen.getByText('No other node is connected')).toBeOnTheScreen();
  expect(screen.getByRole('heading', { name: 'Failing' })).toBeOnTheScreen();
});

test('an older hub shows only schedules', async () => {
  hub.fail('get', '/rules', 404);
  renderWithHub(hub, <JobsScreen />);
  await screen.findByText('Report');
  await waitFor(() => expect(screen.queryByRole('tab')).not.toBeOnTheScreen());
});

test('a new rule is made with a few presses and is on', async () => {
  rules = [];
  await openRules();
  await screen.findByText('No rules yet');
  press('New rule');
  await screen.findByRole('radio', { name: 'phone' });
  pick('radio', 'phone');
  expect(screen.queryByRole('radio', { name: 'desk' })).toBeNull();
  press('Turn on');
  expect(await screen.findByText('Choose what it does.')).toBeOnTheScreen();
  pick('checkbox', 'Wake a computer');
  expect(screen.queryByRole('checkbox', { name: 'server' })).toBeNull();
  pick('checkbox', 'desk');
  pick('checkbox', 'Send me a message');
  fireEvent.changeText(screen.getByLabelText('Message'), 'Welcome');
  const sentence = 'When phone comes home, wake desk and send “Welcome”';
  expect(screen.getByText(sentence)).toBeOnTheScreen();
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')).toEqual([
      {
        name: sentence,
        trigger: { kind: 'home', deviceId: 'phone' },
        actions: [
          { kind: 'wake', deviceId: 'desk' },
          { kind: 'message', text: 'Welcome' },
        ],
        mostPerHour: 6,
        enabled: true,
      },
    ]),
  );
  await sheetToClose('New rule');
});

test('a rule can be said in a sentence to an agent', async () => {
  rules = [];
  await openRules();
  press('New rule');
  press('Say it in a sentence');
  await waitFor(() => expect(goTo).toHaveBeenCalledWith('/agents'));
  const written = () => Object.values(useDraftStore.getState().texts);
  expect(written()).toEqual(['Make a rule: when ']);
  await sheetToClose('New rule');
  press('New rule');
  press('Say it in a sentence');
  await waitFor(() => expect(useAskBoxStore.getState().times).toBe(2));
  expect(written()).toEqual(['Make a rule: when ']);
});

test('a message of one app rings a phone', async () => {
  rules = [];
  await openRules();
  act(() => makeRuleFrom({ trigger: 'message', app: { id: 'com.example.chat', name: 'Chat' } }));
  pick('checkbox', 'Ring a phone');
  fireEvent.press(await screen.findByRole('checkbox', { name: 'phone' }));
  expect(screen.queryByRole('checkbox', { name: 'desk' })).toBeNull();
  expect(screen.getByText('When a message of Chat comes, ring phone')).toBeOnTheScreen();
  pick('radio', 'Any app');
  press('Turn on');
  expect(await screen.findByText('Enter a word.')).toBeOnTheScreen();
  fireEvent.changeText(screen.getByLabelText('With these words'), ' urgent ');
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')).toEqual([
      {
        name: 'When a message with “urgent” comes, ring phone',
        trigger: { kind: 'message', words: 'urgent' },
        actions: [{ kind: 'ring', deviceId: 'phone' }],
        mostPerHour: 6,
        enabled: true,
      },
    ]),
  );
  await sheetToClose('New rule');
});

test('a page is sent to a computer that shows messages', async () => {
  rules = [];
  await openRules();
  press('New rule');
  fireEvent.press(await screen.findByRole('radio', { name: 'phone' }));
  pick('checkbox', 'Send a page to a computer');
  fireEvent.press(await screen.findByRole('checkbox', { name: 'desk' }));
  expect(screen.queryByRole('checkbox', { name: 'server' })).toBeNull();
  fireEvent.changeText(screen.getByLabelText('Page'), 'https://example.com/board/');
  const sentence = 'When phone comes home, send example.com/board to desk';
  expect(screen.getByText(sentence)).toBeOnTheScreen();
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')).toEqual([
      {
        name: sentence,
        trigger: { kind: 'home', deviceId: 'phone' },
        actions: [{ kind: 'send-page', deviceId: 'desk', url: 'https://example.com/board/' }],
        mostPerHour: 6,
        enabled: true,
      },
    ]),
  );
  await sheetToClose('New rule');
});

test('without a computer for agents a rule says that it starts none', async () => {
  rules = [];
  hub.answer('get', '/nodes', { items: [computer('desk', { capabilities: [] })] });
  await openRules();
  press('New rule');
  await screen.findByRole('radio', { name: 'phone' });
  pick('checkbox', 'Start an agent');
  expect(await screen.findByText(/^No computer runs agents yet\./)).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: 'The hub chooses' })).toBeNull();
});

test('a problem starts an agent with a task', async () => {
  rules = [];
  await openRules();
  press('New rule');
  await screen.findByRole('radio', { name: 'phone' });
  pick('radio', 'There is a problem');
  await chooseProblem('The disk of a computer is full');
  pick('checkbox', 'Start an agent');
  expect(holdsTypedText()).toBe(false);
  fireEvent.changeText(screen.getByLabelText('What should it do?'), 'Look what fills it');
  expect(holdsTypedText()).toBe(true);
  const sentence = 'When the disk of a computer is full, ask an agent “Look what fills it”';
  expect(screen.getByText(sentence)).toBeOnTheScreen();
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')).toEqual([
      {
        name: sentence,
        trigger: { kind: 'problem', problem: 'computer-disk' },
        actions: [{ kind: 'start-agent', task: 'Look what fills it' }],
        mostPerHour: 6,
        enabled: true,
      },
    ]),
  );
  await sheetToClose('New rule');
});

test('the form offers what can work, and what the rule has already', async () => {
  const nobody = { chance: 'no-card', helpers: [] } as const;
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'desk', displayName: 'desk', os: 'linux' }),
      createDevice({ id: 'cloud', displayName: 'cloud', os: 'linux', wakeHelp: nobody }),
      createDevice({ id: 'old', displayName: 'old', os: 'linux', wakeHelp: nobody }),
      createDevice({ id: 'spare', displayName: 'spare', os: 'android' }),
    ],
  });
  hub.answer('get', '/nodes', {
    items: [computer('desk'), computer('cloud', { capabilities: [] })],
  });
  const rule = createRule({
    trigger: { kind: 'problem' },
    actions: [{ kind: 'wake', deviceId: 'old', targetName: 'old' }],
  });
  rules = [rule];
  await openRules();
  act(() => void openSheet('rule-sheet', { rule }));
  expect(await screen.findByRole('checkbox', { name: 'desk' })).toBeOnTheScreen();
  expect(screen.getByRole('checkbox', { name: 'old' })).toBeChecked();
  expect(screen.queryByRole('checkbox', { name: 'cloud' })).toBeNull();
  expect(screen.getByText('old: No network card of it is known')).toBeOnTheScreen();
  pick('checkbox', 'old');
  expect(screen.getByRole('checkbox', { name: 'old' })).not.toBeChecked();
  expect(screen.getByText('Only computers with a known network card.')).toBeOnTheScreen();
  pick('checkbox', 'Ring a phone');
  expect(screen.queryByRole('checkbox', { name: 'spare' })).toBeNull();
  pick('checkbox', 'Start an agent');
  expect(await screen.findByRole('radio', { name: 'desk' })).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: 'cloud' })).toBeNull();
  press('Cancel');
  await sheetToClose('Edit rule');
});

test('a computer that shows no messages any more can be taken out of a rule', async () => {
  const page = { kind: 'send-page', url: 'https://example.com/board' } as const;
  const rule = createRule({
    actions: ['desk', 'server'].map((id) => ({ ...page, deviceId: id, targetName: id })),
  });
  rules = [rule];
  await openRules();
  act(() => void openSheet('rule-sheet', { rule }));
  expect(await screen.findByRole('checkbox', { name: 'server' })).toBeChecked();
  pick('checkbox', 'server');
  press('Save');
  await waitFor(() =>
    expect(bodies('PATCH')).toEqual([
      expect.objectContaining({ actions: [{ ...page, deviceId: 'desk' }] }),
    ]),
  );
  await sheetToClose('Edit rule');
});

test('a problem runs a job, and a job that fails sends a message', async () => {
  rules = [];
  await openRules();
  press('New rule');
  pick('radio', 'There is a problem');
  pick('checkbox', 'Run a job');
  fireEvent.press(await screen.findByRole('checkbox', { name: 'Report' }));
  expect(screen.getByText('When there is a problem, run Report')).toBeOnTheScreen();
  await chooseProblem('The disk of a computer is full');
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')).toMatchObject([
      {
        name: 'When the disk of a computer is full, run Report',
        trigger: { kind: 'problem', problem: 'computer-disk' },
      },
    ]),
  );
  await sheetToClose('New rule');
  press('New rule');
  pick('radio', 'A job fails');
  pick('checkbox', 'Send me a message');
  fireEvent.changeText(screen.getByLabelText('Message'), 'Look');
  press('Turn on');
  expect(await screen.findByText('Choose a job.')).toBeOnTheScreen();
  pick('radio', 'Report');
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')[1]).toMatchObject({
      name: 'When Report fails, send “Look”',
      trigger: { kind: 'job-failed', jobId: 'report' },
    }),
  );
  await sheetToClose('New rule');
});

test('a rule that needs a tag says that there is none, instead of staying silent', async () => {
  rules = [];
  await openRules();
  press('New rule');
  await screen.findByRole('radio', { name: 'phone' });
  pick('radio', 'An NFC tag is tapped');
  const reason = await screen.findByText(/^There is no tag yet/);
  expect(reason).not.toHaveProp('role', 'alert');
  press('Turn on');
  expect(screen.getByText(/^There is no tag yet/)).toHaveProp('role', 'alert');
  expect(bodies('POST')).toEqual([]);
  press('Cancel');
  await sheetToClose('New rule');
});

test('a device of one choice is forgotten with another', async () => {
  rules = [];
  await openRules();
  press('New rule');
  fireEvent.press(await screen.findByRole('radio', { name: 'phone' }));
  pick('radio', 'A device turns off');
  expect(screen.getByRole('radio', { name: 'desk' })).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: 'server' })).toBeNull();
  pick('radio', 'An agent is done');
  expect(screen.queryByRole('radio', { name: 'phone' })).toBeNull();
  expect(screen.getByRole('radio', { name: 'Any computer' })).toBeChecked();
  pick('checkbox', 'Ring a phone');
  pick('checkbox', 'phone');
  expect(screen.getByText('When an agent is done, ring phone')).toBeOnTheScreen();
  pick('radio', 'server');
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')).toMatchObject([
      {
        name: 'When an agent on server is done, ring phone',
        trigger: { kind: 'agent-done', deviceId: 'server' },
      },
    ]),
  );
  await sheetToClose('New rule');
});

test('a tag starts a rule', async () => {
  rules = [];
  const door = { id: 'door', name: 'Door', action: { kind: 'start-rules' } } as const;
  hub.answer('get', '/tags', { items: [{ ...door, createdAt: '2026-01-02T03:04:05Z' }] });
  await openRules();
  press('New rule');
  pick('radio', 'An NFC tag is tapped');
  fireEvent.press(await screen.findByRole('radio', { name: 'Door' }));
  pick('checkbox', 'Pause all agents');
  press('Turn on');
  await waitFor(() =>
    expect(bodies('POST')).toMatchObject([
      {
        name: 'When Door is tapped, pause all agents',
        trigger: { kind: 'tag', tagId: 'door' },
        actions: [{ kind: 'pause-agents' }],
      },
    ]),
  );
  await sheetToClose('New rule');
});

test('a rule is turned off in the list', async () => {
  await openRules();
  fireEvent.press(await screen.findByRole('switch', { name: 'Arrive' }));
  await waitFor(() => expect(bodies('PATCH')).toEqual([{ enabled: false }]));
});

const leave = jest.fn();
const openPage = () =>
  renderWithHub(hub, <RulePage ruleId="arrive" onDelete={() => leave} leave={leave} />);

test.each([404, 422])('a link to a rule that answers %i leads to the list', async (status) => {
  leave.mockClear();
  hub.fail('get', '/rules/{ruleId}', status, { detail: 'the rule does not exist' });
  openPage();
  expect(await screen.findByText('This rule no longer exists')).toBeOnTheScreen();
  press('Show all rules');
  expect(leave).toHaveBeenCalled();
});

test('a trial says what would happen and what stands in the way', async () => {
  const trial: RuleTrial = {
    works: false,
    steps: [{ text: 'Wakes desk', problem: 'No network card of this device is known yet' }],
  };
  hub.answer('post', '/rules/{ruleId}/trials', trial);
  openPage();
  await screen.findByRole('heading', { name: 'Arrive' });
  press('Try Arrive');
  expect(await screen.findByText('This would not work now')).toBeOnTheScreen();
  expect(screen.getByText('Wakes desk')).toBeOnTheScreen();
  expect(screen.getByText('No network card of this device is known yet')).toBeOnTheScreen();
  expect(screen.getByText('Only tried. Nothing was done.')).toBeOnTheScreen();
});

test('the history says why a rule did nothing', async () => {
  hub.answer('get', '/rules/{ruleId}/runs', {
    items: [createRuleRun({ state: 'skipped', message: 'It ran too often', count: 3 })],
  });
  openPage();
  expect(await screen.findByText('Not run')).toBeOnTheScreen();
  expect(screen.getByText('It ran too often')).toBeOnTheScreen();
  expect(screen.getByText(/^3 times in a row, last /)).toBeOnTheScreen();
});

test('a deleted rule can be brought back', async () => {
  openPage();
  await screen.findByRole('heading', { name: 'Arrive' });
  press('Delete Arrive');
  expect(leave).toHaveBeenCalled();
  await undoRemoval();
  expect(hub.countOf('delete', '/rules/{ruleId}')).toBe(0);
  press('Delete Arrive');
  await untilRemoved();
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(hub.countOf('delete', '/rules/{ruleId}')).toBe(1);
});
