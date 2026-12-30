import type { AgentApproval } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { useLockStore } from '@/lock/lock-store';
import { createDevice } from '@/testing/device-fixture';
import { createGate } from '@/testing/gate';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { agentPushHref } from '../agent-routes';
import { computer, idOf, installFakeAgents } from '../testing/fake-agents';

jest.mock('expo-local-authentication', () => ({
  SecurityLevel: { NONE: 0, SECRET: 1 },
  authenticateAsync: () => Promise.resolve({ success: false }),
  getEnrolledLevelAsync: () => Promise.resolve(1),
}));

const agents = installFakeAgents();
const { hub } = agents;
const decisionPath = '/agent-approvals/{approvalId}/decision';
const viewport = 500;
const doubleTap = 1_000;

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const answers = () =>
  hub.requests.filter(({ path }) => path.endsWith('/decision')).map(({ body }) => body);

function ask(fields: Partial<AgentApproval> = {}) {
  const session = agents.session({ state: 'waiting' });
  return { session, approval: agents.approval(session, fields) };
}

async function showApproval({ id }: AgentApproval) {
  const app = await agents.open(`/agents/approvals/${id}`);
  await screen.findByTestId('approval-request');
  return app;
}

async function openApproval(approval: AgentApproval) {
  const app = await showApproval(approval);
  await agents.wait(doubleTap);
  return app;
}

function layOut(requestHeight: number) {
  const at = (y: number, height: number) => ({
    nativeEvent: { layout: { x: 0, y, width: 390, height } },
  });
  fireEvent(screen.getByTestId('approval-request'), 'layout', at(0, viewport));
  fireEvent(screen.getByTestId('request-end'), 'layout', at(requestHeight, 0));
}

function scrollTo(offset: number) {
  fireEvent.scroll(screen.getByTestId('approval-request'), {
    nativeEvent: {
      contentOffset: { x: 0, y: offset },
      layoutMeasurement: { width: 390, height: viewport },
      contentSize: { width: 390, height: 5_000 },
    },
  });
}

afterEach(restoreWindow);

describe('what is asked', () => {
  test('shows where, who and the complete request, with hidden characters visible', async () => {
    const lines = Array.from({ length: 120 }, (_, line) => `  line ${line}`).join('\n');
    const { approval } = ask({
      tool: 'Write',
      summary: `file_path: a.sh\ncontent: ${lines}\nblank: "  "\nname: \u202Egnp.sh\u200B`,
    });
    await openApproval(approval);
    await screen.findByText('desk');
    for (const text of ['/home/me/projects/shop', 'Claude Code', 'Work on the shop']) {
      expect(screen.getByText(text)).toBeOnTheScreen();
    }
    expect(screen.getByText('Write')).toBeOnTheScreen();
    const parts = screen.getAllByText(/line \d|gnp/).map(({ props }) => String(props['children']));
    expect(parts.join('\n')).toBe(
      `file_path: a.sh\ncontent: ${lines}\nblank: "  "\nname: \\u{202E}gnp.sh\\u{200B}`,
    );
  });

  test('shows in which worktree the agent works', async () => {
    const { session, approval } = ask();
    const directory = '/home/me/.worktrees/fix-1a2b3c4d';
    agents.change(session, {
      worktree: { from: 'main', directory, branch: 'agent-fix-1a2b3c4d' },
    });
    await openApproval(approval);
    expect(screen.getByText(directory)).toBeOnTheScreen();
    expect(screen.getByText('agent-fix-1a2b3c4d from main')).toBeOnTheScreen();
  });

  test('a request without arguments says so', async () => {
    await openApproval(ask({ summary: '' }).approval);
    expect(screen.getByText('The request has no arguments.')).toBeOnTheScreen();
  });

  test('a request that does not exist is explained', async () => {
    hub.fail('get', '/agent-approvals/{approvalId}', 404, { detail: 'the approval is not here' });
    await agents.open(`/agents/approvals/${idOf(99)}`);
    expect(await screen.findByText('the approval is not here')).toBeOnTheScreen();
  });
});

describe('on a computer', () => {
  const refusal = 'only your phone or tablet can approve this';

  test('the phone is asked again, and a no needs no phone', async () => {
    hub.answer('get', '/approvers', {
      mayApprove: false,
      refusal,
      because: 'phone',
      items: [{ deviceId: 'phone', name: 'Pixel' }],
    });
    hub.fail('post', decisionPath, 403, { type: 'urn:tsynapse:needs-phone', detail: refusal });
    const { approval } = ask({ repeatable: true });
    await openApproval(approval);
    expect(await screen.findByText('Your phone has to approve this: Pixel.')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Allow for this session' })).toBeNull();

    fireEvent.press(button('Ask the phone'));
    expect(await screen.findByText('Sent. Open the message on Pixel.')).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow' }]);
    expect(screen.queryByText('Your answer was not confirmed')).toBeNull();
    expect(button('Send again')).toBeEnabled();
    expect(button('Deny')).toBeEnabled();
  });

  test('workers elsewhere are only allowed by a device that may trust a computer', async () => {
    hub.answer('get', '/approvers', {
      mayApprove: true,
      because: 'setting',
      trustRefusal: 'only a phone or tablet can allow this',
      items: [],
    });
    const worker = { name: 'fix', project: 'shop', nodeId: 'laptop' };
    const { approval } = ask({ worker });
    await openApproval(approval);
    layOut(300);
    expect(await screen.findByText('Only a phone or tablet can allow this.')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
    fireEvent.press(button('Deny'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'deny' }]));
  });
});

describe('allowing', () => {
  test('works only after the end of the request was on the screen', async () => {
    const { approval } = ask();
    await openApproval(approval);
    expect(button('Allow')).toBeDisabled();
    layOut(2_000);
    scrollTo(1_400);
    expect(button('Allow')).toBeDisabled();
    fireEvent.press(button('Allow'));
    await agents.wait(500);
    expect(answers()).toEqual([]);
    expect(screen.getByText('Read the request to its end to allow it.')).toBeOnTheScreen();
    scrollTo(1_500);
    scrollTo(0);
    fireEvent.press(button('Allow'));
    expect(await screen.findByText(/^Allowed from/)).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow' }]);
  });

  test('a short request never asks to be read to its end, and waits against a double tap', async () => {
    await showApproval(ask().approval);
    await screen.findByText('desk');
    layOut(300);
    expect(button('Allow')).toBeDisabled();
    expect(screen.queryByText('Read the request to its end to allow it.')).toBeNull();
    await agents.wait(doubleTap);
    expect(button('Allow')).toBeEnabled();
  });

  test('with large text the time stands above the answers, which take the room they need', async () => {
    resizeWindow(360, 2);
    await openApproval(ask().approval);
    const order = screen
      .getAllByText(/^(Deny|Allow|\d+:\d\d left)$/)
      .map(({ props }) => String(props['children']));
    expect(order).toEqual([expect.stringMatching(/left$/), 'Deny', 'Allow']);
    layOut(300);
    fireEvent.press(button('Allow'));
    expect(await screen.findByText(/^Allowed from/)).toBeOnTheScreen();
  });

  test('needs no scrolling when the whole request fits, and counts two taps as one', async () => {
    const slow = createGate();
    const { approval } = ask();
    hub.answer('post', decisionPath, async () => {
      await slow.pass();
      agents.settle(approval, { status: 'allowed', decidedBy: 'phone' });
      return { ...approval, status: 'allowed', decidedBy: 'phone' };
    });
    await openApproval(approval);
    layOut(300);
    const allow = button('Allow');
    fireEvent.press(allow);
    fireEvent.press(allow);
    fireEvent.press(button('Deny'));
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    expect(button('Deny')).toBeDisabled();
    slow.open();
    expect(await screen.findByText(/^Allowed from/)).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow' }]);
  });

  test('a command can be allowed for the session, under the same conditions', async () => {
    const { approval } = ask({ repeatable: true });
    await openApproval(approval);
    layOut(2_000);
    scrollTo(1_400);
    expect(button('Allow for this session')).toBeDisabled();
    fireEvent.press(button('Allow for this session'));
    await agents.wait(500);
    expect(answers()).toEqual([]);
    scrollTo(1_500);
    fireEvent.press(button('Allow for this session'));
    expect(await screen.findByText(/^Allowed for this session from/)).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', forSession: true }]);
  });

  test('anything but a command is allowed only once', async () => {
    const { approval } = ask();
    await openApproval(approval);
    layOut(300);
    expect(button('Allow')).toBeEnabled();
    expect(screen.queryByRole('button', { name: 'Allow for this session' })).toBeNull();
  });

  test('ignores the second tap of a double tap that opened the request', async () => {
    const { session } = ask();
    const app = await agents.open(`/agents/${session.id}`);
    fireEvent.press(await screen.findByRole('button', { name: 'Show more' }));
    fireEvent.press(await screen.findByRole('button', { name: 'Open the request' }));
    await screen.findByTestId('approval-request');
    layOut(300);
    const [allow, deny] = [button('Allow'), button('Deny')];
    for (const early of [allow, deny]) {
      expect(early).toBeDisabled();
      fireEvent.press(early);
      fireEvent(early, 'pressIn');
    }
    await agents.wait(doubleTap);
    expect(button('Allow')).toBeEnabled();
    expect(button('Deny')).toBeEnabled();
    fireEvent.press(allow);
    fireEvent.press(deny);
    await agents.wait(500);
    expect(answers()).toEqual([]);
    expect(app.getPathname()).toMatch(/^\/agents\/approvals\//);
    fireEvent.press(button('Allow'));
    expect(await screen.findByText(/^Allowed from/)).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow' }]);
  });

  test('starts to wait again for the next request', async () => {
    const [first, second] = [ask().approval, ask({ tool: 'Write' }).approval];
    await openApproval(second);
    fireEvent.press(button('Deny'));
    fireEvent.press(await screen.findByRole('button', { name: 'Next request' }));
    fireEvent.press(await screen.findByRole('button', { name: 'Deny' }));
    await agents.wait(doubleTap);
    expect(answers()).toHaveLength(1);
    fireEvent.press(button('Deny'));
    await waitFor(() => expect(answers()).toHaveLength(2));
    expect(first.tool).toBe('Bash');
  });

  test('is not possible for a request the computer had to cut', async () => {
    const { approval } = ask({
      summary: '7 characters at the end of this request are not shown.\ncommand: ls',
    });
    await openApproval(approval);
    layOut(300);
    expect(button('Allow')).toBeDisabled();
    fireEvent.press(button('Allow'));
    fireEvent.press(button('Deny'));
    expect(await screen.findByText(/^Denied from/)).toBeOnTheScreen();
    expect(answers()).toEqual([
      { decision: 'deny', reason: expect.stringContaining('too long') as string },
    ]);
  });

  test('waits until it is known which computer asks', async () => {
    const slow = createGate();
    hub.answer('get', '/nodes', async () => {
      await slow.pass();
      return { items: agents.known.nodes };
    });
    await openApproval(ask().approval);
    layOut(300);
    expect(screen.getByText('Looking up which computer asks…')).toBeOnTheScreen();
    expect(button('Allow')).toBeDisabled();
    slow.open();
    expect(await screen.findByText('desk')).toBeOnTheScreen();
    expect(button('Allow')).toBeEnabled();
  });

  test.each([
    ['the list of computers does not load', () => hub.fail('get', '/nodes', 422, {})],
    ['the computer is not in the list', () => (agents.known.nodes = [computer('laptop')])],
  ])('is not possible while %s, until it does', async (_, hide) => {
    const { nodes } = agents.known;
    hide();
    await openApproval(ask().approval);
    layOut(300);
    expect(await screen.findByText('It is not known which computer asks')).toBeOnTheScreen();
    expect(button('Allow')).toBeDisabled();
    expect(button('Deny')).toBeEnabled();
    hub.answer('get', '/nodes', { items: nodes });
    fireEvent.press(button('Look again'));
    expect(await screen.findByText('desk')).toBeOnTheScreen();
    expect(button('Allow')).toBeEnabled();
  });

  test('waits for a computer that is away, and can be taken back until then', async () => {
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    const { approval } = ask({ repeatable: true });
    await openApproval(approval);
    expect(await screen.findByText('desk is not connected')).toBeOnTheScreen();
    expect(button('Allow')).toBeDisabled();
    layOut(300);
    expect(screen.getByText('It is sent when desk is back.')).toBeOnTheScreen();
    fireEvent.press(button('Allow for this session'));
    expect(await screen.findByText('Your yes is sent when desk is back')).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', forSession: true, keep: true }]);
    fireEvent.press(button('Take it back'));
    await waitFor(() => expect(button('Allow')).toBeEnabled());
    expect(screen.queryByText(/^Your yes is sent/)).not.toBeOnTheScreen();
  });

  test('a yes that is already on its way cannot be taken back, and says what became of it', async () => {
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    const { approval } = ask();
    await openApproval(approval);
    layOut(300);
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('Your yes is sent when desk is back')).toBeOnTheScreen();
    hub.fail('delete', decisionPath, 409, { detail: 'no answer waits any more' });
    agents.settle(approval, { status: 'allowed', decidedBy: 'phone', keptAnswer: undefined });
    fireEvent.press(button('Take it back'));
    expect(await screen.findByText(/^Allowed from/)).toBeOnTheScreen();
  });

  test('a yes does not replace a no that another device gave meanwhile', async () => {
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    const { approval } = ask();
    await openApproval(approval);
    layOut(300);
    const givenAt = new Date().toISOString();
    agents.settle(approval, { keptAnswer: { decision: 'deny', givenBy: 'tablet', givenAt } });
    hub.fail('post', decisionPath, 409, { detail: 'the request already has another answer' });
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('Your no is sent when desk is back')).toBeOnTheScreen();
    expect(screen.getByText('Your answer did not count')).toBeOnTheScreen();
    fireEvent.press(button('Take it back'));
    await waitFor(() => expect(button('Allow')).toBeEnabled());
    expect(screen.queryByText('Your answer did not count')).not.toBeOnTheScreen();
  });

  test('an older hub that keeps no answer says that it needs an update', async () => {
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    await openApproval(ask().approval);
    layOut(300);
    hub.fail('post', decisionPath, 422, {
      errors: [{ message: 'unexpected property', location: 'body.keep' }],
    });
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('The hub needs an update for this.')).toBeOnTheScreen();
  });

  test.each([
    [{ status: 'expired' }, 'Your yes came too late'],
    [{ status: 'denied' }, 'Your yes was not needed any more'],
  ] as const)('one that did not arrive says so: %o', async (settled, words) => {
    const givenAt = new Date().toISOString();
    const keptAnswer = { decision: 'allow', givenBy: 'phone', givenAt } as const;
    await openApproval(ask({ ...settled, keptAnswer }).approval);
    expect(await screen.findByText(words)).toBeOnTheScreen();
  });

  test('offers to wake the computer that is away, but never the one of the hub', async () => {
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    const desk = createDevice({
      id: 'desk',
      online: false,
      config: { macAddress: '00:00:5e:00:53:01' },
    });
    hub.answer('get', '/devices', { items: [desk] });
    await openApproval(ask().approval);
    await hub.connect();
    expect(await screen.findByRole('button', { name: 'Wake desk' })).toBeEnabled();
    hub.answer('get', '/devices', { items: [{ ...desk, hostsHub: true }] });
    hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
    await waitFor(() => expect(screen.queryByText('Wake desk')).not.toBeOnTheScreen());
  });

  test('says when the computer left just before the answer, and lets the owner repeat', async () => {
    await openApproval(ask().approval);
    layOut(300);
    hub.fail('post', decisionPath, 503, { detail: 'the computer is not connected' });
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('Your answer was not confirmed')).toBeOnTheScreen();
    expect(screen.getByText('the computer is not connected')).toBeOnTheScreen();
    expect(button('Allow')).toBeEnabled();
  });

  test('an answer that got lost on the way can be repeated', async () => {
    await openApproval(ask().approval);
    layOut(300);
    hub.reachable = false;
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('Your answer was not confirmed')).toBeOnTheScreen();
    hub.reachable = true;
    fireEvent.press(button('Allow'));
    expect(await screen.findByText(/^Allowed from/)).toBeOnTheScreen();
    expect(answers()).toHaveLength(2);
  });
});

describe('denying', () => {
  test('carries a reason, and an empty one is left out', async () => {
    const first = ask().approval;
    const second = ask().approval;
    await openApproval(first);
    fireEvent.press(button('Deny with a reason…'));
    fireEvent.changeText(screen.getByLabelText('Reason for a no'), '  use pnpm instead ');
    fireEvent.press(button('Deny'));
    expect(await screen.findByText(/^Denied from/)).toBeOnTheScreen();
    expect(screen.getByText('use pnpm instead')).toBeOnTheScreen();

    fireEvent.press(await screen.findByRole('button', { name: 'Next request' }));
    fireEvent.press(await screen.findByRole('button', { name: 'Deny with a reason…' }));
    await agents.wait(doubleTap);
    expect(screen.getByLabelText('Reason for a no').props['value']).toBe('');
    fireEvent.changeText(screen.getByLabelText('Reason for a no'), '  ');
    fireEvent.press(button('Deny'));
    await waitFor(() => expect(answers()).toHaveLength(2));
    expect(answers()).toEqual([
      { decision: 'deny', reason: 'use pnpm instead' },
      { decision: 'deny' },
    ]);
    expect(second.id).not.toBe(first.id);
  });
});

describe('too late', () => {
  const expired = { status: 'expired', reason: 'nobody answered in time' } as const;

  test('an answer to a request that already expired does not count and says so', async () => {
    const { approval } = ask();
    await openApproval(approval);
    layOut(300);
    agents.settle(approval, expired);
    hub.fail('post', decisionPath, 409, { detail: 'the request expired before this answer' });
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('Your answer did not count')).toBeOnTheScreen();
    expect(screen.getByText('the request expired before this answer')).toBeOnTheScreen();
    expect(await screen.findByText('Nobody answered in time, which is a no')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Deny' })).toBeNull();
    expect(answers()).toHaveLength(1);
  });

  test('a request that expired before it was opened offers no answer', async () => {
    await openApproval(ask(expired).approval);
    expect(screen.getByText('Nobody answered in time, which is a no')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
  });

  test('time running out on the screen asks the hub instead of deciding here', async () => {
    const { approval } = ask({ expiresAt: new Date(Date.now() + 30_000).toISOString() });
    await openApproval(approval);
    layOut(300);
    expect(screen.getByText(/0:\d\d left/)).toBeOnTheScreen();
    agents.settle(approval, expired);
    await agents.wait(45_000);
    expect(await screen.findByText('Nobody answered in time, which is a no')).toBeOnTheScreen();
  });

  test('somebody else answers while the request is open', async () => {
    const { approval } = ask();
    await openApproval(approval);
    await hub.connect();
    agents.settle(approval, { status: 'denied', decidedBy: 'tablet', reason: 'not now' });
    agents.announceApproval(approval);
    expect(await screen.findByText('Denied from another device')).toBeOnTheScreen();
    expect(screen.getByText('not now')).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
  });

  test('a request that was withdrawn says that nobody answered it', async () => {
    await openApproval(ask({ status: 'denied', reason: 'the session was stopped' }).approval);
    expect(screen.getByText('Closed without an answer')).toBeOnTheScreen();
    expect(screen.getByText('the session was stopped')).toBeOnTheScreen();
  });
});

describe('from a notification', () => {
  const [sessionId, approvalId] = [idOf(1), idOf(2)];

  test.each([
    [{ category: 'agents', sessionId, approvalId }, { approvalId }],
    [{ category: 'agents', sessionId }, { sessionId }],
    [{ category: 'agents', sessionId, approvalId: '../settings' }, { sessionId }],
    [
      { category: 'agents', projectId: idOf(3), pullRequest: '12' },
      { projectId: idOf(3), number: '12' },
    ],
  ])('%j opens what it is about', (push, params) => {
    expect(agentPushHref(push)).toEqual(expect.objectContaining({ params }));
  });

  test('a notification without a usable id opens the list, and others are not for agents', () => {
    expect(agentPushHref({ category: 'agents', sessionId: 7 })).toBe('/agents');
    expect(agentPushHref({ category: 'agents', projectId: idOf(3), pullRequest: '../12' })).toBe(
      '/agents',
    );
    expect(agentPushHref({ category: 'jobs', sessionId })).toBeUndefined();
    expect(agentPushHref({})).toBeUndefined();
  });

  test('a locked app shows and sends nothing before the owner is recognised', async () => {
    const { approval } = ask();
    act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
    await agents.open(`/agents/approvals/${approval.id}`);
    await agents.wait(1_000);
    expect(button('Unlock')).toBeOnTheScreen();
    expect(screen.queryByTestId('approval-request')).toBeNull();
    expect(hub.requests).toEqual([]);
    act(() => useLockStore.getState().unlock());
    expect(await screen.findByTestId('approval-request')).toBeOnTheScreen();
  });

  test('back leads to the agents when the app was opened by the notification', async () => {
    const app = await openApproval(ask().approval);
    fireEvent.press(button('Back'));
    await waitFor(() => expect(app.getPathname()).toBe('/agents'));
  });
});
