import type { AgentApproval, AgentStepGuard } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { phone, resetPhone } from '@/testing/fake-phone';

import { computer, installFakeAgents } from '../testing/fake-agents';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const agents = installFakeAgents();
const { hub } = agents;

const key = { state: 'there', publicKey: 'a2V5', code: 'e404 bcda b955 e94e aff3' } as const;
const about = 'In the folder shop: sudo make install';
const questionPath = '/agent-approvals/{approvalId}/question';
const doubleTap = 1_000;

const button = (name: string) => screen.getByRole('button', { name });
const answers = () =>
  hub.requests.filter(({ path }) => path.endsWith('/decision')).map(({ body }) => body);

const statementFor = (subject: string, action = 'agent.dangerous-step') => ({
  statement: {
    action,
    subject,
    about,
    computer: 'desk',
    computerName: 'desk',
    number: 'AQ==',
    until: 1,
  },
});

const guardIs = (guard: Partial<AgentStepGuard>) =>
  hub.answer('post', '/agent-step-guards/{nodeId}/question', {
    isOn: false,
    knowsKey: false,
    program: '/bin/tsyn',
    ...guard,
  });

async function ask(fields: Partial<AgentApproval> = {}) {
  const session = agents.session({ state: 'waiting' });
  const approval = agents.approval(session, {
    summary: 'command: sudo make install',
    dangers: ['becomes_root', 'something new'],
    ...fields,
  });
  hub.answer('post', questionPath, statementFor(approval.id));
  await agents.open(`/agents/approvals/${approval.id}`);
  await screen.findByTestId('approval-request');
  await agents.wait(doubleTap);
  const at = (y: number, height: number) => ({
    nativeEvent: { layout: { x: 0, y, width: 390, height } },
  });
  fireEvent(screen.getByTestId('approval-request'), 'layout', at(0, 500));
  fireEvent(screen.getByTestId('request-end'), 'layout', at(100, 0));
  return approval;
}

beforeEach(() => {
  resetPhone();
  phone.ownerKey = key;
});

test('a dangerous step says why and is allowed with a fingerprint', async () => {
  await ask();
  expect(screen.getByText('A dangerous step')).toBeOnTheScreen();
  expect(screen.getByText('Runs with all rights of the computer')).toBeOnTheScreen();
  await waitFor(() => expect(button('Allow')).toBeEnabled());
  fireEvent.press(button('Allow'));
  await waitFor(() => expect(answers()).toEqual([{ decision: 'allow', signature: 'c2lnbmVk' }]));
  expect(phone.signed.map((signed) => signed.about)).toEqual([about]);
});

test('without a finger the step is not allowed, and a no needs none', async () => {
  phone.fingerprint = 'blocked';
  await ask();
  await waitFor(() => expect(button('Allow')).toBeEnabled());
  fireEvent.press(button('Allow'));
  expect(await screen.findByText(/^The fingerprint reader is locked/)).toBeOnTheScreen();
  expect(answers()).toEqual([]);
  fireEvent.press(button('Deny'));
  await waitFor(() => expect(answers()).toEqual([{ decision: 'deny' }]));
});

test('words about something else are not signed', async () => {
  const { id } = await ask();
  hub.answer('post', questionPath, statementFor(id, 'agent.without-checks'));
  await waitFor(() => expect(button('Allow')).toBeEnabled());
  fireEvent.press(button('Allow'));
  expect(await screen.findByText(/^The computer asked for something else/)).toBeOnTheScreen();
  expect(phone.signed).toEqual([]);
  expect(answers()).toEqual([]);
});

test('a phone that the computer does not know gets the command for it', async () => {
  guardIs({ isOn: true });
  await ask();
  hub.answer('post', questionPath, { program: '/bin/tsyn' });
  await waitFor(() => expect(button('Allow')).toBeEnabled());
  fireEvent.press(button('Allow'));
  expect(
    await screen.findByText("sudo '/bin/tsyn' owner-key --allow a2V5 --for steps"),
  ).toBeOnTheScreen();
  expect(screen.getByText(key.code)).toBeOnTheScreen();
  expect(answers()).toEqual([]);
});

test('for a computer that is away there is only a no', async () => {
  hub.answer('get', '/nodes', { items: [computer('desk', { connected: false })] });
  await ask();
  expect(
    await screen.findByText('A dangerous step can only be allowed while desk is connected.'),
  ).toBeOnTheScreen();
  expect(button('Allow')).toBeDisabled();
  expect(button('Deny')).toBeEnabled();
});

test('an ordinary request asks for no finger', async () => {
  await ask({ dangers: undefined, summary: 'command: pnpm test' });
  expect(screen.queryByText('A dangerous step')).toBeNull();
  await waitFor(() => expect(button('Allow')).toBeEnabled());
  fireEvent.press(button('Allow'));
  await waitFor(() => expect(answers()).toEqual([{ decision: 'allow' }]));
  expect(phone.signed).toEqual([]);
});
