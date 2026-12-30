import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { PixelRatio } from 'react-native';

import * as keyboard from '@/keyboard/keyboard-frame';
import { phone, resetPhone } from '@/testing/fake-phone';
import { createGate } from '@/testing/gate';

import { computer, installFakeAgents } from '../testing/fake-agents';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const agents = installFakeAgents();
const { hub } = agents;
const decisionPath = '/agent-approvals/{approvalId}/decision';
const doubleTap = 1_000;
const command = { line: 'pnpm test', place: 'shop', folder: '.', shared: true, days: 90 } as const;

const card = () => screen.getByLabelText(/^Request for/);
const button = (name: string) => within(card()).getByRole('button', { name });
const answers = () =>
  hub.requests.filter(({ path }) => path.endsWith('/decision')).map(({ body }) => body);

async function show(session: AgentSession, fields: Partial<AgentApproval> = {}) {
  const approval = agents.approval(session, fields);
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText(/^Request for/);
  return approval;
}

const at = (y: number, height: number) => ({
  nativeEvent: { layout: { x: 0, y, width: 390, height } },
});
const oneLine = 20;

function layOut(whole = oneLine, shown = oneLine) {
  const last = (id: string) => {
    const all = screen.getAllByTestId(id, { includeHiddenElements: true });
    const newest = all.at(-1);
    if (!newest) throw new Error(`there is no ${id}`);
    return newest;
  };
  fireEvent(last('words shown'), 'layout', at(0, shown));
  fireEvent(last('words in full'), 'layout', at(0, whole));
}

async function ask(fields: Partial<AgentApproval> = {}) {
  const session = agents.session({ state: 'waiting' });
  const approval = await show(session, fields);
  layOut();
  await agents.wait(doubleTap);
  return { session, approval };
}

beforeEach(resetPhone);
afterEach(() => jest.restoreAllMocks());

describe('answering in the conversation', () => {
  test('allows a short command without leaving the page', async () => {
    const { session } = await ask();
    expect(within(card()).getByText(/^Bash\s+pnpm test$/)).toBeOnTheScreen();
    expect(within(card()).getByText(/ left$/)).toBeOnTheScreen();
    fireEvent.press(button('Allow'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'allow' }]));
    expect(await screen.findByLabelText(/^Allowed, Bash/)).toBeOnTheScreen();
    expect(screen).toHavePathname(`/agents/${session.id}`);
    await agents.wait(3_000);
    expect(screen.queryByLabelText(/Bash/)).toBeNull();
  });

  test.each([
    [1, 'Allow'],
    [2, /^Review the request for Bash/],
  ])('above a keyboard, letters at %s leave room for %s', async (letters, name) => {
    jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(letters);
    jest.spyOn(keyboard, 'useKeyboardShown').mockReturnValue(true);
    const session = agents.session({ state: 'waiting' });
    agents.approval(session);
    await agents.open(`/agents/${session.id}`);
    expect(await screen.findByRole('button', { name })).toBeOnTheScreen();
    expect(screen.queryAllByRole('button', { name: 'Deny' })).toHaveLength(letters === 1 ? 1 : 0);
  });

  test('denies a change of a file in place too', async () => {
    const session = agents.session({ state: 'waiting' });
    await show(session, {
      tool: 'Write',
      summary: 'file_path: /home/me/shop/src/a.ts\ncontent: 1',
    });
    expect(within(card()).getByText(/^Write\s+src\/a\.ts$/)).toBeOnTheScreen();
    await agents.wait(doubleTap);
    fireEvent.press(button('Deny'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'deny' }]));
  });

  test('denies it too', async () => {
    await ask();
    fireEvent.press(button('Deny'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'deny' }]));
  });

  test('takes no press in the first second, also not one that began in it', async () => {
    await show(agents.session({ state: 'waiting' }));
    layOut();
    const early = ['Allow', 'Deny'].map(button);
    for (const known of early) {
      expect(known).toBeDisabled();
      fireEvent.press(known);
    }
    await agents.wait(doubleTap);
    early.forEach((known) => fireEvent.press(known));
    await agents.wait(500);
    expect(answers()).toEqual([]);
    expect(button('Allow')).toBeEnabled();
  });

  test('counts two presses as one', async () => {
    const slow = createGate();
    const { approval } = await ask();
    hub.answer('post', decisionPath, async () => {
      await slow.pass();
      agents.settle(approval, { status: 'allowed', decidedBy: 'phone' });
      return { ...approval, status: 'allowed', decidedBy: 'phone' };
    });
    const [allow, deny] = [button('Allow'), button('Deny')];
    fireEvent.press(allow);
    fireEvent.press(allow);
    fireEvent.press(deny);
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    expect(button('Deny')).toBeDisabled();
    slow.open();
    expect(await screen.findByLabelText(/^Allowed, Bash/)).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow' }]);
  });

  test('says that an answer from elsewhere was first', async () => {
    const { approval } = await ask();
    agents.settle(approval, { status: 'denied', decidedBy: 'tablet' });
    hub.fail('post', decisionPath, 409, { detail: 'the request was answered already' });
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('Your answer did not count')).toBeOnTheScreen();
    expect(await screen.findByLabelText(/^Denied, Bash/)).toBeOnTheScreen();
    await agents.wait(3_000);
    expect(screen.getByText('Your answer did not count')).toBeOnTheScreen();
    await agents.wait(5_000);
    expect(screen.queryByText('Your answer did not count')).toBeNull();
  });

  test('an answer that got lost can be repeated', async () => {
    await ask();
    hub.fail('post', decisionPath, 503, { detail: 'the computer is not connected' });
    fireEvent.press(button('Allow'));
    expect(await screen.findByText('Your answer was not confirmed')).toBeOnTheScreen();
    await waitFor(() => expect(button('Allow')).toBeEnabled());
  });
});

describe('a longer request', () => {
  const lines = Array.from({ length: 8 }, (_, line) => `line ${line}\u200B`).join('\n');

  test('is shortened, and allowed only after its end was on the screen', async () => {
    await ask({ summary: lines });
    layOut(160, 40);
    expect(within(card()).queryByRole('button', { name: 'Allow' })).toBeNull();
    expect(button('Deny')).toBeEnabled();

    fireEvent.press(button('Show all'));
    expect(within(card()).getByText(/line 7\\u\{200B\}$/)).toBeOnTheScreen();
    expect(screen.getByText('Read the request to its end to allow it.')).toBeOnTheScreen();
    const scroller = screen.getByTestId('whole request');
    fireEvent(scroller, 'layout', at(0, 200));
    fireEvent(screen.getByTestId('request-end'), 'layout', at(300, 0));
    await agents.wait(doubleTap);
    expect(button('Allow')).toBeDisabled();
    fireEvent.scroll(scroller, {
      nativeEvent: {
        contentOffset: { x: 0, y: 100 },
        layoutMeasurement: { width: 390, height: 200 },
        contentSize: { width: 390, height: 300 },
      },
    });
    fireEvent.press(button('Allow'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'allow' }]));
  });

  test('takes no second press where the button that shows it all was', async () => {
    await ask({ summary: lines });
    layOut(60, 40);
    fireEvent.press(button('Show all'));
    fireEvent(screen.getByTestId('whole request'), 'layout', at(0, 200));
    fireEvent(screen.getByTestId('request-end'), 'layout', at(60, 0));
    expect(button('Allow')).toBeDisabled();
    fireEvent.press(button('Allow'));
    await agents.wait(doubleTap);
    expect(answers()).toEqual([]);
    expect(button('Allow')).toBeEnabled();
  });

  test('is not allowed before it is known how much of it is in sight', async () => {
    await show(agents.session({ state: 'waiting' }));
    await agents.wait(doubleTap);
    expect(button('Allow')).toBeDisabled();
  });

  test.each([
    ['a long command', { summary: `command: ${'x'.repeat(900)}` }],
    ['hidden characters that make it long', { summary: '\u200B'.repeat(200) }],
    [
      'a request that was cut',
      { summary: '7 characters at the end of this request are not shown.' },
    ],
    ['a change of a file', { tool: 'Edit', summary: 'file_path: a.ts' }],
    [
      'workers on another computer, which a yes allows for good',
      { worker: { name: 'fix', project: 'shop', nodeId: 'laptop' }, summary: 'task: Fix it' },
    ],
    ['a change of files by Codex', { tool: 'file change', summary: 'changes: a.ts' }],
  ])('has its own page for %s', async (_, fields) => {
    const session = agents.session({ state: 'waiting' });
    const { id } = agents.approval(session, fields);
    await agents.open(`/agents/${session.id}`);
    await screen.findByLabelText(/^Request for/);
    expect(within(card()).queryByRole('button', { name: 'Allow' })).toBeNull();
    fireEvent.press(button('Review'));
    await agents.wait(300);
    expect(screen).toHavePathname(`/agents/approvals/${id}`);
  });
});

describe('what protects an answer', () => {
  test('a device that may not approve asks the phone', async () => {
    const refusal = 'only your phone or tablet can approve this';
    hub.answer('get', '/approvers', {
      mayApprove: false,
      refusal,
      because: 'phone',
      items: [{ deviceId: 'phone', name: 'Pixel' }],
    });
    hub.fail('post', decisionPath, 403, { type: 'urn:tsynapse:needs-phone', detail: refusal });
    agents.known.nodes = [computer('desk', { trust: { given: [], mayAllow: true } })];
    await ask({ command });
    expect(await screen.findByText('Your phone has to approve this: Pixel.')).toBeOnTheScreen();
    expect(within(card()).queryByRole('button', { name: 'Allow' })).toBeNull();
    expect(within(card()).queryByRole('button', { name: 'Always…' })).toBeNull();
    fireEvent.press(button('Ask the phone'));
    expect(await screen.findByText('Sent. Open the message on Pixel.')).toBeOnTheScreen();
  });

  test('a dangerous step says why and needs a fingerprint', async () => {
    phone.ownerKey = { state: 'there', publicKey: 'a2V5', code: 'e404 bcda b955 e94e aff3' };
    hub.answer('post', '/agent-approvals/{approvalId}/question', ({ path }) => ({
      statement: {
        action: 'agent.dangerous-step',
        subject: path.split('/')[2] ?? '',
        about: 'sudo make install',
        computer: 'desk',
        computerName: 'desk',
        number: 'AQ==',
        until: 1,
      },
    }));
    await ask({ summary: 'command: sudo make install', dangers: ['becomes_root'] });
    expect(screen.getByText('Runs with all rights of the computer')).toBeOnTheScreen();
    fireEvent.press(button('Allow'));
    await waitFor(() => expect(answers()).toEqual([{ decision: 'allow', signature: 'c2lnbmVk' }]));
  });

  test('without the computer it can only be denied', async () => {
    agents.known.nodes = [computer('laptop')];
    await ask();
    expect(screen.getByText('Without the computer it can only be denied.')).toBeOnTheScreen();
    expect(button('Allow')).toBeDisabled();
    expect(button('Deny')).toBeEnabled();
  });

  test('a yes for a computer that is away waits there, and says so', async () => {
    agents.known.nodes = [computer('desk', { connected: false })];
    const { approval } = await ask();
    expect(screen.getByText('It is sent when desk is back.')).toBeOnTheScreen();
    const givenAt = new Date().toISOString();
    hub.answer('post', decisionPath, () => {
      const keptAnswer = { decision: 'allow', givenBy: 'phone', givenAt } as const;
      agents.settle(approval, { keptAnswer });
      return { ...approval, keptAnswer };
    });
    fireEvent.press(button('Allow'));
    expect(
      await screen.findByRole('button', { name: /^Your yes waits for the computer/ }),
    ).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', keep: true }]);
  });

  test('always is offered only where the device may trust the computer', async () => {
    agents.known.nodes = [computer('desk', { trust: { given: [], mayAllow: true } })];
    await ask({ command });
    expect(within(card()).queryByRole('button', { name: 'Always…' })).toBeNull();
    fireEvent.press(button('Show more'));
    fireEvent.press(button('Always…'));
    expect(await screen.findByText('Always allow this?')).toBeOnTheScreen();
    expect(answers()).toEqual([]);
  });
});

test('a manager answers for a worker, and sees whose request it is', async () => {
  const manager = agents.session();
  const worker = agents.session({ state: 'waiting', role: 'worker' });
  const { id: projectId } = agents.project(manager, [worker]);
  await show(manager, { sessionId: worker.id, projectId, role: 'worker' });
  layOut();
  expect(await within(card()).findByText(/^Worker of shop · desk/)).toBeOnTheScreen();
  await agents.wait(doubleTap);
  fireEvent.press(button('Allow'));
  await waitFor(() => expect(answers()).toEqual([{ decision: 'allow' }]));
});

test('the next request waits a second of its own in the place of the last one', async () => {
  const { session, approval } = await ask();
  agents.approval(session, { summary: 'command: rm -rf build' });
  fireEvent.press(button('Allow'));
  await waitFor(() => expect(answers()).toHaveLength(1));
  act(() => agents.announceApproval(approval));
  expect(await screen.findByText(/rm -rf build$/)).toBeOnTheScreen();
  layOut();
  expect(button('Allow')).toBeDisabled();
  await agents.wait(doubleTap);
  expect(button('Allow')).toBeEnabled();
});
