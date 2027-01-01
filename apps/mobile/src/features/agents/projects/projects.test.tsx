import type {
  AgentProject,
  AgentSession,
  ChangeProjectInputBody,
  ChangeSessionInputBody,
} from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { confirm, showToast } from '@tsynapse/ui';

import { createGate } from '@/testing/gate';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { installFakeAgents } from '../testing/fake-agents';
import { openDetails } from '../testing/open-details';
import { openPart } from '../testing/open-part';

import { withoutMarks } from './project-words';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  showToast: jest.fn(),
  confirm: jest.fn(),
}));

const toast = jest.mocked(showToast);
const agree = jest.mocked(confirm);
const agents = installFakeAgents();
const { hub } = agents;

const inPlace = { kept: false, pinned: false, archived: false };
const sessionWith = (fields: Partial<AgentSession>) => agents.session({ ...inPlace, ...fields });

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const openMenuOf = async (name: string | RegExp) => fireEvent(await button(name), 'longPress');

function sent(method: string): readonly unknown[] {
  return hub.requests
    .filter(
      (request) => request.method === method && /agent-(projects|sessions)/.test(request.path),
    )
    .map(({ body }) => body);
}

function shop(fields: Partial<AgentProject> = {}) {
  const manager = sessionWith({ title: 'Release 4', state: 'working' });
  const cards = sessionWith({ title: 'Saved cards', state: 'working', role: 'worker' });
  const search = sessionWith({
    title: 'Faster search',
    state: 'idle',
    role: 'worker',
    nodeId: 'laptop',
    provider: 'codex',
    directory: '/code/shop',
  });
  const question = sessionWith({ title: 'Why is it slow?', state: 'idle' });
  const project = agents.project(manager, [cards, search, question], {
    saying: 'Cards and search are **being built**.',
    ...fields,
  });
  return { project, manager, cards, search, question };
}

function garden(): { readonly project: AgentProject; readonly manager: AgentSession } {
  const manager = sessionWith({
    title: 'Beds',
    state: 'idle',
    nodeId: 'laptop',
    directory: '/code/garden',
  });
  return { project: agents.project(manager, [], { name: 'garden' }), manager };
}

beforeEach(() => {
  hub.answer('patch', '/agent-projects/{projectId}', ({ path, body }) => {
    const changed = agents.known.projects?.find(({ id }) => path.endsWith(id));
    if (!changed) throw new Error('No such project');
    const { name, hidden, pinned } = body as ChangeProjectInputBody;
    const project = {
      ...changed,
      ...(name === undefined ? {} : { name }),
      ...(hidden === undefined ? {} : { hidden }),
      ...(pinned === undefined ? {} : { pinned }),
    };
    agents.known.projects = agents.known.projects?.map((other) =>
      other.id === project.id ? project : other,
    );
    return project;
  });
  hub.answer('patch', '/agent-sessions/{sessionId}', ({ path, body }) => {
    const session = agents.known.sessions.find(({ id }) => path.endsWith(id));
    if (!session) throw new Error('No such session');
    const {
      projectId,
      newProject,
      role = newProject ? 'manager' : undefined,
    } = body as ChangeSessionInputBody;
    const { role: before, ...rest } = session;
    return {
      ...rest,
      ...(before && projectId === undefined ? { role: before } : {}),
      ...(projectId ? { projectId, moved: true } : {}),
      ...(role === 'manager' || role === 'worker' ? { role } : {}),
    };
  });
});

test('a project is one card: its manager, what it says, its computers and its workers', async () => {
  const { manager } = shop();
  const app = await agents.open('/agents');
  const card = await button(/^shop, Working/);
  expect(within(card).getByText('Cards and search are being built.')).toBeOnTheScreen();
  expect(within(card).getByText('desk and laptop')).toBeOnTheScreen();
  expect(within(card).getByText(', 4 agents')).toBeOnTheScreen();
  expect(card).toHaveAccessibleName(/at work on desk, idle on laptop, 2 workers, 1 more/);
  for (const title of ['Release 4', 'Saved cards', 'Faster search', 'Why is it slow?']) {
    expect(screen.queryByText(title)).toBeNull();
  }
  fireEvent.press(card);
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${manager.id}`));
});

test('the page of a project shows the manager, the workers, the computers and the rest', async () => {
  const { project, search } = shop({ repository: 'example.com/ada/shop' });
  const app = await agents.open('/agents');
  await openMenuOf(/^shop, Working/);
  await press('About the project');
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/projects/${project.id}`));
  expect(await screen.findByText('example.com/ada/shop')).toBeOnTheScreen();
  expect(await button(/^Release 4, Working, desk · Claude Code/)).toBeOnTheScreen();
  expect(await button(/^Saved cards, Working, desk · Claude Code/)).toBeOnTheScreen();
  expect(await button(/^Faster search, Idle, laptop · Codex/)).toBeOnTheScreen();
  expect(await button(/^Why is it slow\?, Your turn, desk · Claude Code/)).toBeOnTheScreen();
  expect(screen.getByText(/^1 agent, last at work .+ ago \/code\/shop$/)).toBeOnTheScreen();
  await press(/^Faster search/);
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${search.id}`));
  await openDetails();
  expect(await button('About the project. Worker of shop')).toBeOnTheScreen();
});

test('one agent alone is called an agent and no manager', async () => {
  const { project } = garden();
  await agents.open(`/agents/projects/${project.id}`);
  expect(await button(/^Beds, Your turn, laptop/)).toBeOnTheScreen();
  expect(screen.getByText('Agent')).toBeOnTheScreen();
  expect(screen.queryByText('Manager')).not.toBeOnTheScreen();
});

test('a request of a worker shows on the card, at the manager and at the project, once', async () => {
  const { project, manager, cards } = shop({ waiting: 1 });
  agents.approval(cards, { projectId: project.id, role: 'worker', summary: 'command: pnpm add x' });
  const review = 'Review the request for Bash, Worker of shop · desk · Claude Code';
  await agents.open('/agents');
  expect(await button(/^shop, Working, 1 waiting for you/)).toBeOnTheScreen();
  expect(await button(review)).toBeOnTheScreen();
  await agents.open(`/agents/${manager.id}`);
  expect(
    await screen.findByLabelText('Request for Bash, Worker of shop · desk · Claude Code'),
  ).toBeOnTheScreen();
  expect(screen.queryByText(/^An agent waits for your answer/)).toBeNull();
  await agents.open(`/agents/projects/${project.id}`);
  expect(await button(review)).toBeOnTheScreen();
  expect(screen.queryByText(/^An agent waits for your answer/)).toBeNull();
});

test('a project keeps the place of what it knows until that is here', async () => {
  const { project, cards } = shop({ waiting: 1 });
  agents.approval(cards, { projectId: project.id, role: 'worker', summary: 'command: pnpm add x' });
  const gate = createGate();
  hub.answer('get', '/agent-approvals', async () => {
    await gate.pass();
    return { items: agents.known.approvals };
  });
  hub.answer('get', '/agent-sessions', async () => {
    await gate.pass();
    return { items: agents.known.sessions };
  });
  await agents.open(`/agents/projects/${project.id}`);
  expect(await screen.findByLabelText('Loading workers…')).toBeBusy();
  expect(screen.getByLabelText('Loading other conversations…')).toBeOnTheScreen();
  await press('Needs your answer, Show 1 request');
  expect(await button('Needs your answer, Show 1 request')).toBeBusy();
  gate.open();
  expect(await button(/^Review the request for Bash/)).toBeOnTheScreen();
  expect(await button(/^Saved cards/)).toBeOnTheScreen();
  expect(await button(/^Why is it slow/)).toBeOnTheScreen();
  expect(screen.queryByLabelText(/^Loading (workers|other conversations)/)).toBeNull();
});

test('a project is renamed, pinned and hidden from its menu, and hiding is undone', async () => {
  const { project } = shop();
  await agents.open('/agents');
  await openMenuOf(/^shop, Working/);
  await press('Rename');
  fireEvent.changeText(await screen.findByLabelText('Name'), ' The shop ');
  await press('Save');
  await waitFor(() => expect(sent('PATCH')).toEqual([{ name: 'The shop' }]));

  await openMenuOf(/^The shop, Working/);
  await press('Pin');
  await waitFor(() => expect(sent('PATCH').at(-1)).toEqual({ pinned: true }));

  await openMenuOf(/^The shop, Working/);
  await press('Hide');
  await waitFor(() => expect(sent('PATCH').at(-1)).toEqual({ hidden: true }));
  await waitFor(() => expect(screen.queryByText('The shop')).not.toBeOnTheScreen());
  expect(toast.mock.lastCall?.[0]).toMatchObject({ title: 'Hidden' });

  await openPart('Archive');
  expect(await screen.findByText('Hidden projects')).toBeOnTheScreen();
  expect(await button(/^The shop/)).toBeOnTheScreen();
  toast.mock.lastCall?.[0].action?.onPress();
  await waitFor(() => expect(sent('PATCH').at(-1)).toEqual({ hidden: false }));
  expect(agents.known.projects?.find(({ id }) => id === project.id)?.hidden).toBe(false);
});

test('two projects are joined only after the owner agreed', async () => {
  const { project } = shop();
  const { project: other } = garden();
  hub.answer('post', '/agent-projects/{projectId}/merge', project);
  await agents.open(`/agents/projects/${other.id}`);
  agree.mockResolvedValueOnce(false);
  await press('Join with another project');
  await press(/^shop/);
  await waitFor(() => expect(agree).toHaveBeenCalledTimes(1));
  expect(agree.mock.lastCall?.[0]).toMatchObject({ title: 'Join garden with shop?' });
  expect(sent('POST')).toEqual([]);
  agree.mockResolvedValueOnce(true);
  await press(/^shop/);
  await waitFor(() => expect(sent('POST')).toEqual([{ into: project.id }]));
  await waitFor(() => expect(toast.mock.lastCall?.[0]).toMatchObject({ title: 'Joined' }));
});

test('a session moves without taking the place of the manager, and back again', async () => {
  const { project } = shop();
  const lone = sessionWith({ title: 'All my work', state: 'idle', directory: '/home/me' });
  agents.project(lone, [], { kind: 'session', name: 'All my work' });
  await agents.open('/agents');
  await openMenuOf(/^All my work/);
  await press('Move to a project');
  expect(await screen.findByRole('switch', { name: 'Make it the manager' })).not.toBeChecked();
  await press(/^shop, desk/);
  await waitFor(() => expect(sent('PATCH')).toEqual([{ projectId: project.id }]));
  await waitFor(() =>
    expect(toast.mock.lastCall?.[0]).toMatchObject({ message: 'It belongs to shop now.' }),
  );
  toast.mock.lastCall?.[0].action?.onPress();
  await waitFor(() => expect(sent('PATCH').at(-1)).toEqual({ projectId: '', role: 'manager' }));
  await waitFor(() => expect(toast.mock.lastCall?.[0]).toMatchObject({ title: 'Moved back' }));
});

test('undo gives the project the manager back that was replaced', async () => {
  const { project, question } = shop();
  const { project: other, manager: replaced } = garden();
  agents.change(question, { moved: true });
  await agents.open(`/agents/${question.id}`);
  await press(/^Show the details/);
  await press('Move to a project');
  fireEvent.press(await screen.findByRole('switch', { name: 'Make it the manager' }));
  await press(/^garden/);
  await waitFor(() => expect(sent('PATCH')).toEqual([{ projectId: other.id, role: 'manager' }]));
  await waitFor(() =>
    expect(toast.mock.lastCall?.[0]).toMatchObject({
      message: 'It belongs to garden as its manager now.',
    }),
  );
  toast.mock.lastCall?.[0].action?.onPress();
  await waitFor(() =>
    expect(sent('PATCH').slice(1)).toEqual([{ projectId: project.id }, { role: 'manager' }]),
  );
  expect(hub.requests.findLast(({ method }) => method === 'PATCH')?.path).toContain(replaced.id);
});

test('a session gets a new project although there is no other one', async () => {
  const lone = sessionWith({ title: 'All my work', state: 'idle', directory: '/home/me' });
  agents.project(lone, [], { kind: 'session', name: 'All my work' });
  await agents.open('/agents');
  await openMenuOf(/^All my work/);
  await press('Move to a project');
  await press('New project');
  const name = await screen.findByLabelText('Name');
  expect(name.props.value).toBe('All my work');
  fireEvent.changeText(name, ' ');
  await press('Make the project');
  expect(await screen.findByText('Give it a name.')).toBeOnTheScreen();
  expect(sent('PATCH')).toEqual([]);
  fireEvent.changeText(name, 'The shops');
  await press('Make the project');
  await waitFor(() => expect(sent('PATCH')).toEqual([{ newProject: 'The shops' }]));
  await waitFor(() =>
    expect(toast.mock.lastCall?.[0]).toMatchObject({
      title: 'Project made',
      message: 'This session is the manager of The shops now.',
    }),
  );
  toast.mock.lastCall?.[0].action?.onPress();
  await waitFor(() => expect(sent('PATCH').at(-1)).toMatchObject({ projectId: '' }));
});

test('a hub that cannot make a project yet says what it needs', async () => {
  const lone = sessionWith({ title: 'All my work', state: 'idle', directory: '/home/me' });
  agents.project(lone, [], { kind: 'session', name: 'All my work' });
  hub.fail('patch', '/agent-sessions/{sessionId}', 422, {
    detail: 'validation failed',
    errors: [{ location: 'body.newProject', message: 'unexpected property' }],
  });
  await agents.open('/agents');
  await openMenuOf(/^All my work/);
  await press('Move to a project');
  await press('New project');
  await press('Make the project');
  expect(await screen.findByText('The hub needs an update for this.')).toBeOnTheScreen();
});

test('another conversation of the project becomes the manager from its menu', async () => {
  const { project } = shop();
  await agents.open(`/agents/projects/${project.id}`);
  await openMenuOf(/^Why is it slow/);
  await press('Make it the manager');
  await waitFor(() => expect(sent('PATCH')).toEqual([{ role: 'manager' }]));
  expect(toast.mock.lastCall?.[0]).toMatchObject({ title: 'It is the manager now' });
});

test('a project that is gone says so', async () => {
  shop();
  hub.fail('get', '/agent-projects/{projectId}', 404, { detail: 'no such project' });
  await agents.open('/agents/projects/0197a000-0000-7000-8000-000000009999');
  expect(await screen.findByText('This project no longer exists')).toBeOnTheScreen();
});

test('what the hub refuses is said in its words', async () => {
  shop();
  hub.fail('patch', '/agent-projects/{projectId}', 409, { detail: 'the project has no manager' });
  await agents.open('/agents');
  await openMenuOf(/^shop, Working/);
  await press('Pin');
  await waitFor(() =>
    expect(toast.mock.lastCall?.[0]).toMatchObject({
      message: expect.stringMatching(/^the project has no manager/i) as string,
    }),
  );
});

describe('in a wide window', () => {
  beforeEach(() => resizeWindow(1280));
  afterEach(restoreWindow);

  test('the manager and the project open beside the list, and the card stays marked', async () => {
    const { project, manager } = shop();
    const app = await agents.open('/agents');
    const current = async (name: RegExp) => (await button(name)).props['aria-current'] as unknown;
    await press(/^shop, Working/);
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?show=${manager.id}`));
    await waitFor(async () => expect(await current(/^shop, Working/)).toBe(true));
    await openMenuOf(/^shop, Working/);
    await press('About the project');
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?project=${project.id}`));
    expect(await current(/^shop, Working/)).toBe(true);
  });
});

test('what a manager says loses its marks and keeps its words', () => {
  expect(withoutMarks('## Done\n\n- **Cards** in `cart.ts`\n- see [the plan](https://x.y/z)')).toBe(
    'Done Cards in cart.ts see the plan',
  );
});

test('an agent keeps the place of its project until that is here', async () => {
  const { project, manager } = shop();
  const gate = createGate();
  hub.answer('get', '/agent-projects/{projectId}', async () => {
    await gate.pass();
    return project;
  });
  await agents.open(`/agents/${manager.id}`);
  await openDetails();
  expect(await screen.findByLabelText('Loading the project…')).toBeBusy();
  gate.open();
  expect(await button(/^About the project. Manager of shop/)).toBeOnTheScreen();
  expect(screen.queryByLabelText('Loading the project…')).not.toBeOnTheScreen();
});

test('the archive shows hidden projects together with its list, and asks for both at once', async () => {
  const { project } = shop({ hidden: true });
  sessionWith({ title: 'title old', state: 'idle', archived: true });
  const gate = createGate();
  const answerOf = (query: Readonly<Record<string, string>>) =>
    agents.known.sessions.filter(
      ({ archived }) => String(archived) === (query['archived'] ?? 'false'),
    );
  hub.answer('get', '/agent-sessions', async ({ query }) => {
    if (query['archived']) await gate.pass();
    return { items: answerOf(query) };
  });
  hub.answer('get', '/agent-projects', { items: [project] });
  await agents.open('/agents?tab=archive');
  await waitFor(() =>
    expect(hub.requests.filter(({ query }) => query['hidden'] === 'true')).toHaveLength(1),
  );
  await screen.findByLabelText('Loading the archive…');
  expect(screen.queryByText('Hidden projects')).not.toBeOnTheScreen();
  gate.open();
  expect(await screen.findByText('Hidden projects')).toBeOnTheScreen();
  expect(await screen.findByText('title old')).toBeOnTheScreen();
});
