import type { AgentApproval } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const doubleTap = 1_000;

const button = (label: string | RegExp) => screen.getByRole('button', { name: label });
const answers = () =>
  hub.requests.filter(({ path }) => path.endsWith('/decision')).map(({ body }) => body);

async function showPlan(fields: Partial<AgentApproval> = {}) {
  const session = agents.session({ state: 'waiting', planning: true, approvalPolicy: 'edit' });
  const approval = agents.approval(session, {
    kind: 'plan',
    tool: 'plan',
    summary: '# Move the shop\n\n1. Copy the tables\n2. Switch over',
    ...fields,
  });
  await agents.open(`/agents/approvals/${approval.id}`);
  await screen.findByTestId('approval-request');
  await screen.findByText(/^desk · /);
}

async function openPlan(fields: Partial<AgentApproval> = {}) {
  await showPlan(fields);
  await agents.wait(doubleTap);
}

function layOut(planHeight: number, viewport = 500) {
  const at = (y: number, height: number) => ({
    nativeEvent: { layout: { x: 0, y, width: 390, height } },
  });
  fireEvent(screen.getByTestId('approval-request'), 'layout', at(0, viewport));
  fireEvent(screen.getByTestId('request-end'), 'layout', at(planHeight, 0));
}

test('a plan is approved after it was read to its end', async () => {
  await openPlan();
  expect(screen.getByRole('heading', { name: 'Move the shop' })).toBeOnTheScreen();
  expect(button('Approve')).toBeDisabled();
  expect(screen.getByText('Read the plan to its end to approve it.')).toBeOnTheScreen();
  layOut(300);
  expect(
    screen.getByText('After that it changes files in its folder on its own.'),
  ).toBeOnTheScreen();
  fireEvent.press(button('Approve'));
  expect(await screen.findByText(/^Approved from/)).toBeOnTheScreen();
  expect(answers()).toEqual([{ decision: 'allow' }]);
});

test('a short plan never asks to be read to its end, and waits against a double tap', async () => {
  await showPlan();
  layOut(300);
  expect(button('Approve')).toBeDisabled();
  expect(screen.queryByText('Read the plan to its end to approve it.')).toBeNull();
  await agents.wait(doubleTap);
  expect(button('Approve')).toBeEnabled();
});

test('a sentence sends it back', async () => {
  await openPlan();
  fireEvent.press(button('Change it…'));
  expect(button('Send')).toBeDisabled();
  fireEvent.changeText(screen.getByLabelText('What should change?'), ' keep the old tables ');
  fireEvent.press(button('Send'));
  expect(await screen.findByText(/^A change was asked for from/)).toBeOnTheScreen();
  expect(screen.getByText('keep the old tables')).toBeOnTheScreen();
  expect(answers()).toEqual([{ decision: 'deny', reason: 'keep the old tables' }]);
});

test('a plan is rejected without a word', async () => {
  await openPlan();
  fireEvent.press(button('Reject it and stop'));
  expect(await screen.findByText(/^Rejected from/)).toBeOnTheScreen();
  expect(answers()).toEqual([{ decision: 'deny' }]);
});

test('a plan that was cut can only be sent back', async () => {
  await openPlan({ summary: '9 characters at the end of this request are not shown.\n# Long' });
  layOut(300);
  expect(screen.queryByRole('button', { name: 'Approve' })).toBeNull();
  fireEvent.press(button('Send'));
  await waitFor(() =>
    expect(answers()).toEqual([
      { decision: 'deny', reason: expect.stringContaining('shorter') as string },
    ]),
  );
});
