import type { AgentApproval, AgentApprovalRule, AgentWorkerRule } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { hubNeedsUpdate } from '@/hub/needs-update';
import { ownerAgrees } from '@/lock/authenticate';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';

jest.mock('@/lock/authenticate', () => ({
  ...jest.requireActual<object>('@/lock/authenticate'),
  ownerAgrees: jest.fn(() => Promise.resolve(true)),
}));
jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(() => Promise.resolve(true)),
}));

const mockAgrees = jest.mocked(ownerAgrees);
const agents = installFakeAgents();
const { hub } = agents;
const doubleTap = 1_000;
const command = { line: 'pnpm test', place: 'shop', folder: '.', shared: true, days: 90 } as const;
const trusted = { given: [], mayAllow: true };
const warning = /^The agent can change what this runs/;

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const answers = () =>
  hub.requests.filter(({ path }) => path.endsWith('/decision')).map(({ body }) => body);

function rule(fields: Partial<AgentApprovalRule> = {}): AgentApprovalRule {
  return {
    id: idOf(900),
    line: 'pnpm test',
    place: 'shop',
    repository: 'example.com/me/shop',
    folder: '.',
    nodeId: 'desk',
    policy: 'edit',
    madeBy: 'phone',
    madeAt: new Date(Date.now() - 7 * 86_400_000).toISOString(),
    endsAt: new Date(Date.now() + 83 * 86_400_000).toISOString(),
    uses: 0,
    ...fields,
  };
}

function workersRule(fields: Partial<AgentWorkerRule> = {}): AgentWorkerRule {
  return {
    id: idOf(910),
    projectId: idOf(911),
    project: 'shop',
    nodeId: 'laptop',
    madeBy: 'phone',
    madeAt: new Date(Date.now() - 86_400_000).toISOString(),
    uses: 0,
    ...fields,
  };
}

async function openRequest(fields: Partial<AgentApproval>, provider = 'claude') {
  const session = agents.session({ state: 'waiting', provider });
  const approval = agents.approval(session, { repeatable: true, ...fields });
  await agents.open(`/agents/approvals/${approval.id}`);
  await screen.findByTestId('approval-request');
  await agents.wait(doubleTap);
  const at = (y: number, height: number) => ({
    nativeEvent: { layout: { x: 0, y, width: 390, height } },
  });
  fireEvent(screen.getByTestId('approval-request'), 'layout', at(0, 500));
  fireEvent(screen.getByTestId('request-end'), 'layout', at(300, 0));
  await screen.findByText('desk');
}

beforeEach(() => {
  hub.answer('get', '/nodes', () => ({
    items: ['desk', 'laptop', 'server'].map((id) => computer(id, { trust: trusted })),
  }));
});

describe('a yes that lasts', () => {
  test('counts on the computer that asks and on those that are chosen', async () => {
    await openRequest({ command: { ...command, policy: 'edit' } });
    fireEvent.press(button('Always…'));
    expect(await screen.findByText('In every copy of shop on desk.')).toBeOnTheScreen();
    expect(screen.getByText(warning)).toBeOnTheScreen();
    expect(screen.getByText('It asks again after 90 days.')).toBeOnTheScreen();
    expect(screen.queryByRole('checkbox', { name: 'desk' })).toBeNull();
    expect(screen.getByRole('checkbox', { name: 'laptop' })).not.toBeChecked();

    fireEvent.press(button('Always allow'));
    expect(answers()).toEqual([]);
    await agents.wait(doubleTap);
    fireEvent.press(screen.getByRole('checkbox', { name: 'server' }));
    fireEvent.press(button('Always allow'));
    expect(await screen.findByText(/^Always allowed from/)).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', always: { nodeIds: ['desk', 'server'] } }]);
    await waitFor(() => expect(screen.queryByText(warning)).not.toBeOnTheScreen());
  });

  test('says less for a command that only reads, and offers no other computer without an address', async () => {
    await openRequest(
      {
        command: {
          line: 'ls',
          place: 'notes',
          folder: 'server',
          onlyReads: true,
          policy: 'ask',
          days: 90,
        },
      },
      'codex',
    );
    fireEvent.press(button('Always…'));
    expect(
      await screen.findByText('In every copy of notes on desk, in the folder server.'),
    ).toBeOnTheScreen();
    expect(screen.getByText('Codex runs it outside of its sandbox.')).toBeOnTheScreen();
    expect(screen.queryByRole('checkbox')).toBeNull();
    expect(
      screen.getByText(/Agents that change files on their own still ask\.$/),
    ).toBeOnTheScreen();
  });

  test('a refusal of the hub is shown and the request still waits', async () => {
    const detail = 'only the person who gave the agent its task can allow this';
    hub.fail('post', '/agent-approvals/{approvalId}/decision', 403, { detail });
    await openRequest({ command: { ...command, policy: 'edit' } });
    fireEvent.press(button('Always…'));
    await screen.findByText(warning);
    await agents.wait(doubleTap);
    fireEvent.press(button('Always allow'));
    expect(await screen.findByText('Your answer was not confirmed')).toBeOnTheScreen();
    expect(screen.getByText(new RegExp(detail, 'i'))).toBeOnTheScreen();
    expect(button('Always allow')).toBeEnabled();
  });

  test('a command that may delete something cannot be allowed always, and says why', async () => {
    await openRequest({ command: { ...command, line: 'rm -r dist', never: 'may_delete' } });
    expect(
      screen.getByText('“Always” is not possible: it may delete something.'),
    ).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Always…' })).toBeNull();
    expect(button('Allow for this session')).toBeEnabled();
  });

  test('is not offered while the computer is away, because it is never kept for later', async () => {
    const away = { trust: trusted, connected: false };
    hub.answer('get', '/nodes', () => ({ items: [computer('desk', away)] }));
    await openRequest({ command: { ...command, policy: 'edit' } });
    expect(screen.getByText('It is sent when desk is back.')).toBeOnTheScreen();
    expect(button('Allow for this session')).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Always…' })).toBeNull();
    expect(screen.queryByText(/“Always”/)).toBeNull();

    hub.answer('get', '/nodes', () => ({ items: [computer('desk', { trust: trusted })] }));
    await agents.hub.connect();
    expect(await screen.findByRole('button', { name: 'Always…' })).toBeEnabled();
  });

  test('is not kept when the computer leaves while the sheet is open', async () => {
    const detail = 'the computer is not connected, so it cannot receive the answer';
    await openRequest({ command: { ...command, policy: 'edit' } });
    fireEvent.press(button('Always…'));
    await screen.findByText(warning);
    await agents.wait(doubleTap);
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    hub.fail('post', '/agent-approvals/{approvalId}/decision', 503, { detail });
    fireEvent.press(button('Always allow'));
    expect(await screen.findByText('Your answer was not confirmed')).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', always: { nodeIds: ['desk'] } }]);
  });

  test('is not offered on a device that may not trust the computer', async () => {
    hub.answer('get', '/nodes', () => ({
      items: [computer('desk', { trust: { given: [], mayAllow: false } })],
    }));
    await openRequest({ command: { ...command, policy: 'edit' } });
    expect(button('Allow')).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Always…' })).toBeNull();
  });
});

test('a request that such a yes answered says so', async () => {
  const session = agents.session();
  const approval = agents.approval(session, {
    status: 'allowed',
    decidedAt: new Date().toISOString(),
    ruleId: idOf(900),
    command: { ...command, policy: 'edit' },
  });
  await agents.open(`/agents/approvals/${approval.id}`);
  expect(await screen.findByText('Allowed without asking you')).toBeOnTheScreen();
});

describe('the list', () => {
  test('is found in the settings, and a command can be made to ask again', async () => {
    let kept = [
      rule({ uses: 48, usedAt: new Date(Date.now() - 120_000).toISOString() }),
      rule({ id: idOf(901), line: 'make', folder: 'web', nodeId: 'laptop', policy: 'ask' }),
    ];
    hub.answer('get', '/agent-approval-rules', () => ({ items: kept }));
    hub.answer('delete', '/agent-approval-rules/{ruleId}', ({ path }) => {
      kept = kept.filter(({ id }) => !path.endsWith(id));
      return undefined;
    });
    await agents.open('/settings/agents');
    fireEvent.press(await screen.findByRole('button', { name: 'Allowed commands' }));
    expect(await screen.findByText('shop · desk')).toBeOnTheScreen();
    expect(
      screen.getByText(/^Used 48 times, last 2 min ago · asks again in 2 months$/),
    ).toBeOnTheScreen();
    expect(screen.getByText('shop/web · laptop · only for agents that ask first')).toBeTruthy();
    expect(screen.getByText(/^Not used yet/)).toBeOnTheScreen();

    fireEvent.press(button('Ask again about pnpm test'));
    await waitFor(() => expect(screen.queryByText('shop · desk')).not.toBeOnTheScreen());
    expect(kept.map(({ line }) => line)).toEqual(['make']);
  });

  test('one that a restore turned off is turned on by its owner', async () => {
    let kept = rule({ off: true, uses: 48 });
    hub.answer('get', '/agent-approval-rules', () => ({ items: [kept] }));
    hub.answer('put', '/agent-approval-rules/{ruleId}/yes', () => (kept = rule({ uses: 48 })));
    const asked = () => hub.countOf('put', `/agent-approval-rules/${kept.id}/yes`);
    await agents.open('/settings/allowed-commands');
    expect(await screen.findByText(/^Off since the hub was restored/)).toBeOnTheScreen();
    mockAgrees.mockResolvedValueOnce(false);
    fireEvent.press(button('Turn on pnpm test'));
    await waitFor(() => expect(mockAgrees).toHaveBeenCalledTimes(1));
    expect(asked()).toBe(0);
    fireEvent.press(button('Turn on pnpm test'));
    await waitFor(() => expect(screen.queryByText(/^Off since/)).not.toBeOnTheScreen());
    expect(asked()).toBe(1);
  });

  test('one that this device may not turn on again says why', async () => {
    const refusal = 'a computer cannot allow itself, use another device';
    const trust = { given: [], mayAllow: false, refusal };
    hub.answer('get', '/nodes', { items: [computer('desk', { trust })] });
    hub.answer('get', '/agent-approval-rules', { items: [rule({ off: true })] });
    await agents.open('/settings/allowed-commands');
    expect(await screen.findByText(/^A computer cannot allow itself/)).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Turn on pnpm test' })).toBeNull();
  });

  test('a command stays in it when the hub did not hear it', async () => {
    hub.answer('get', '/agent-approval-rules', () => ({ items: [rule()] }));
    hub.fail('delete', '/agent-approval-rules/{ruleId}', 503);
    await agents.open('/settings/allowed-commands');
    fireEvent.press(await screen.findByRole('button', { name: 'Ask again about pnpm test' }));
    expect(await screen.findByText('Still allowed')).toBeOnTheScreen();
    expect(screen.getByText('pnpm test')).toBeOnTheScreen();
  });

  test('says how a command gets into it', async () => {
    hub.answer('get', '/agent-approval-rules', () => ({ items: [] }));
    await agents.open('/settings/allowed-commands');
    expect(await screen.findByText('Every command asks')).toBeOnTheScreen();
  });

  test('an older hub says what it needs', async () => {
    hub.fail('get', '/agent-approval-rules', 404);
    await agents.open('/settings/allowed-commands');
    expect(await screen.findByText(hubNeedsUpdate.title)).toBeOnTheScreen();
  });

  test('names where workers may start, and lets the next one ask again', async () => {
    let workers = [workersRule({ uses: 3, usedAt: new Date(Date.now() - 120_000).toISOString() })];
    hub.answer('get', '/agent-approval-rules', () => ({ items: [rule()], workers }));
    hub.answer('delete', '/agent-approval-rules/{ruleId}', () => {
      workers = [];
      return undefined;
    });
    await agents.open('/settings/allowed-commands');
    expect(await screen.findByRole('heading', { name: 'Workers on other computers' })).toBeTruthy();
    expect(screen.getByText('Workers of shop')).toBeOnTheScreen();
    expect(screen.getByText('Used 3 times, last 2 min ago')).toBeOnTheScreen();
    fireEvent.press(button('Ask again about Workers of shop'));
    await waitFor(() => expect(screen.queryByText('Workers of shop')).not.toBeOnTheScreen());
    expect(screen.queryByRole('heading', { name: 'Commands' })).toBeNull();
    expect(screen.getByText('pnpm test')).toBeOnTheScreen();
  });

  test('workers that a restore turned off are turned on by the owner', async () => {
    let kept = workersRule({ off: true });
    hub.answer('get', '/agent-approval-rules', () => ({ items: [], workers: [kept] }));
    hub.answer('put', '/agent-approval-rules/{ruleId}/yes', () => {
      kept = workersRule();
      return rule();
    });
    await agents.open('/settings/allowed-commands');
    fireEvent.press(await screen.findByRole('button', { name: 'Turn on Workers of shop' }));
    expect(await screen.findByText('Not used yet')).toBeOnTheScreen();
    expect(mockAgrees).toHaveBeenLastCalledWith('Always allow Workers of shop on laptop');
  });
});

describe('a worker on another computer', () => {
  const worker = { name: 'fix', project: 'shop', nodeId: 'laptop' };
  const tool = 'Start a worker on another computer';

  test('is allowed with one yes, which says how far it goes', async () => {
    await openRequest({ tool, repeatable: false, worker });
    expect(screen.getByText('laptop')).toBeOnTheScreen();
    expect(
      screen.getByText(/^Every worker of shop may then start on laptop without a question\./),
    ).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Always…' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Allow for this session' })).toBeNull();
    fireEvent.press(button('Allow'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'allow' }]));
  });

  test('is answered at once while the computer of the manager is away', async () => {
    const away = { trust: trusted, connected: false };
    hub.answer('get', '/nodes', () => ({ items: [computer('desk', away), computer('laptop')] }));
    await openRequest({ tool, repeatable: false, worker });
    expect(screen.queryByText('It is sent when desk is back.')).toBeNull();
    fireEvent.press(button('Deny'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'deny' }]));
  });
});
