import type { AgentTemplate, AgentTemplateContent, StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const review: AgentTemplate = {
  id: '0197a000-0000-7000-8000-00000000a001',
  name: 'Review',
  prompt: 'Read the last changes',
  approvalPolicy: 'read_only',
  targets: [
    { nodeId: 'laptop', provider: 'codex', directory: '/sites', model: 'small' },
    { nodeId: 'gone', provider: 'claude', directory: '/old' },
  ],
  changedAt: '2026-01-02T03:04:05Z',
};

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const field = () => screen.getByLabelText('What should it do?');
const sent = (path: string) =>
  hub.requests.filter((request) => request.method === 'POST' && request.path === path);

async function openStart(items: readonly AgentTemplate[]) {
  hub.answer('get', '/agent-templates', { items: [...items] });
  await agents.open('/agents/start');
  await screen.findByLabelText('What should it do?');
}

async function choose(name: string) {
  fireEvent.press(await screen.findByRole('button', { name: /^Template, / }));
  fireEvent.press(await screen.findByText(name));
  await screen.findByRole('button', { name: `Template, ${name}` });
}

test('a template fills the form, says what it cannot use, and starts like it was saved', async () => {
  hub.answer('post', '/agent-sessions', { items: [agents.session({})] });
  await openStart([review]);
  await choose('Review');
  expect(field().props['value']).toBe('Read the last changes');
  expect(screen.getByRole('checkbox', { name: '/sites' })).toBeChecked();
  expect(button(/^What it may do: Only read/)).toBeOnTheScreen();
  expect(
    screen.getByText(
      'Left out, because its agent cannot start there now: a computer that is no longer in the list',
    ),
  ).toBeOnTheScreen();
  fireEvent.press(button('Start'));
  await waitFor(() => expect(sent('/agent-sessions')).toHaveLength(1));
  expect(sent('/agent-sessions')[0]?.body as StartAgentsInputBody).toEqual({
    prompt: 'Read the last changes',
    approvalPolicy: 'read_only',
    targets: [{ nodeId: 'laptop', provider: 'codex', directory: '/sites', model: 'small' }],
  });
});

test('a text that was typed comes back with Undo', async () => {
  await openStart([review]);
  fireEvent.changeText(field(), 'My own words');
  await choose('Review');
  expect(field().props['value']).toBe('Read the last changes');
  fireEvent.press(await screen.findByRole('button', { name: 'Undo' }));
  expect(field().props['value']).toBe('My own words');
  expect(button('Template, Choose one')).toBeOnTheScreen();
});

test('a changed template is saved under its name and keeps the computer that is gone', async () => {
  hub.answer('post', '/agent-templates', ({ body }) => ({
    ...(body as AgentTemplateContent),
    id: review.id,
    changedAt: review.changedAt,
  }));
  await openStart([review]);
  await choose('Review');
  fireEvent.changeText(field(), 'Read the last ten changes');
  fireEvent.press(button('Save as template'));
  expect(
    await screen.findByText('This replaces the template with the same name.'),
  ).toBeOnTheScreen();
  fireEvent.press(button('Replace'));
  await waitFor(() => expect(sent('/agent-templates')).toHaveLength(1));
  const { id: _, changedAt: __, ...content } = review;
  expect(sent('/agent-templates')[0]?.body).toEqual({
    ...content,
    prompt: 'Read the last ten changes',
  });
});

test('a hub without templates offers none', async () => {
  hub.fail('get', '/agent-templates', 404, { detail: 'nothing is here' });
  await agents.open('/agents/start');
  await screen.findByLabelText('What should it do?');
  await waitFor(() =>
    expect(hub.requests.some(({ path }) => path === '/agent-templates')).toBe(true),
  );
  expect(screen.queryByRole('button', { name: 'Save as template' })).toBeNull();
  expect(screen.queryByText(/Could not load/)).toBeNull();
});
