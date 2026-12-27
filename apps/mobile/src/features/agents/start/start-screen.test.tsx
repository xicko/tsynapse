import type { AgentSession, StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { savedDrafts } from '@/drafts/draft-store';
import { problem } from '@/testing/fake-hub';
import { storage, storageKeys } from '@/storage/storage';
import { createGate } from '@/testing/gate';

import { computer, installFakeAgents } from '../testing/fake-agents';

import { targetLimit } from './choices';
import { savedStarts, useLastStartStore } from './last-start-store';

const agents = installFakeAgents();
const { hub } = agents;

const prompt = 'Fix the checkout test and nothing else';
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const chosen = (title: string) =>
  screen.getByRole('button', { name: new RegExp(`^What it may do: ${title}`) });
const choice = (role: 'checkbox' | 'radio', name: string | RegExp) =>
  screen.getByRole(role, { name });
const pick = (name: string | RegExp) => fireEvent.press(choice('checkbox', name));
const field = () => screen.getByLabelText('What should it do?');
const started = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-sessions')
    .map(({ body }) => body as StartAgentsInputBody);

async function openStart(url = '/agents/start') {
  const app = await agents.open(url);
  await screen.findByLabelText('What should it do?');
  return app;
}

function answerStarts(fieldsOf: (index: number) => Partial<AgentSession> = () => ({})) {
  hub.answer('post', '/agent-sessions', ({ body }) => {
    const { targets, approvalPolicy = 'ask' } = body as StartAgentsInputBody;
    return {
      items: (targets ?? []).map(({ nodeId, provider, directory }, index) =>
        agents.session({
          nodeId,
          provider,
          directory,
          prompt,
          approvalPolicy,
          ...fieldsOf(index),
        }),
      ),
    };
  });
}

describe('starting', () => {
  test('one agent asks before it changes anything unless told otherwise, and opens', async () => {
    answerStarts();
    const app = await openStart();
    expect(chosen('Ask me first')).toBeOnTheScreen();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    expect(choice('checkbox', '/home/me/projects')).toBeChecked();
    press('Start');
    await waitFor(() => expect(app.getPathname()).toMatch(/^\/agents\/0197a000/));
    expect(started()).toEqual([
      {
        prompt,
        approvalPolicy: 'ask',
        targets: [{ nodeId: 'desk', provider: 'claude', directory: '/home/me/projects' }],
      },
    ]);
  });

  test('an agent without a login says so, and one that works is chosen first', async () => {
    const problem = 'installed, but not logged in. Start it once on this computer and log in';
    agents.known.providers = {
      problems: [],
      items: [
        { nodeId: 'desk', name: 'claude', version: '2.1.4', directories: ['/code'], problem },
        {
          nodeId: 'desk',
          name: 'codex',
          version: '0.99.0',
          directories: ['/code'],
          missing: ['/Volumes/Work'],
        },
      ],
    };
    await openStart();
    pick(/^desk/);
    expect(choice('radio', /^Codex/)).toBeChecked();
    expect(screen.getByText('Cannot be opened now: /Volumes/Work')).toBeOnTheScreen();
    expect(screen.queryByText(/will probably not start/)).toBeNull();
    fireEvent.press(choice('radio', /^Claude/));
    expect(screen.getByText('Claude Code will probably not start')).toBeOnTheScreen();
    expect(screen.getByText(`${problem.replace('installed', 'Installed')}.`)).toBeOnTheScreen();
  });

  test('several computers and folders start together, each with its own outcome', async () => {
    answerStarts((index) =>
      index === 1 ? { state: 'failed', failure: 'codex is not logged in' } : {},
    );
    await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    pick(/^laptop/);
    pick('/code');
    pick('/sites');
    fireEvent.press(chosen('Ask me first'));
    fireEvent.press(choice('radio', /^Only read/));
    press('Start 3 agents');
    expect(await screen.findByText('2 of 3 started')).toBeOnTheScreen();
    expect(screen.getByText('Did not start: codex is not logged in')).toBeOnTheScreen();
    expect(started()[0]?.approvalPolicy).toBe('read_only');
    expect(started()[0]?.targets).toHaveLength(3);

    answerStarts();
    press('Try the failed one again');
    expect(field().props['value']).toBe(prompt);
    press('Start');
    await waitFor(() => expect(started()).toHaveLength(2));
    expect(started()[1]).toEqual({
      prompt,
      approvalPolicy: 'read_only',
      targets: [{ nodeId: 'laptop', provider: 'codex', directory: '/code' }],
    });
  });

  test('another folder and a model are sent as written', async () => {
    answerStarts();
    await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    pick('/home/me/projects');
    press('Another folder or model');
    fireEvent.changeText(screen.getByLabelText('Find another folder'), ' /home/me/projects/shop ');
    press('Add');
    fireEvent.changeText(screen.getByLabelText('Model'), ' small ');
    press('Start');
    await waitFor(() => expect(started()).toHaveLength(1));
    expect(started()[0]?.targets).toEqual([
      {
        nodeId: 'desk',
        provider: 'claude',
        directory: '/home/me/projects/shop',
        model: 'small',
      },
    ]);
  });

  test('a folder is found by its name and a model is picked from a list', async () => {
    const models = [
      { id: 'opus', name: 'Opus' },
      { id: 'sonnet', name: 'Sonnet' },
    ];
    const directories = ['/code'];
    agents.known.providers = {
      problems: [],
      items: [{ nodeId: 'desk', name: 'claude', version: '2.2.0', directories, models }],
    };
    hub.answer('get', '/agent-folders', () => ({
      complete: true,
      items: ['/code/shop-web', '/code/clients/shop-api', '/code/notes'].map((path) => ({ path })),
    }));
    answerStarts();
    await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    pick('/code');
    press('Another folder or model');
    expect(await screen.findByRole('checkbox', { name: '/code/notes' })).toBeOnTheScreen();
    const finder = screen.getByLabelText('Find another folder');
    fireEvent.changeText(finder, 'API shop');
    expect(screen.queryByRole('checkbox', { name: '/code/shop-web' })).toBeNull();
    pick('/code/clients/shop-api');
    expect(choice('checkbox', '/code/clients/shop-api')).toBeChecked();
    fireEvent.changeText(finder, 'nothing like it');
    expect(screen.getByText(/^No folder with this name/)).toBeOnTheScreen();
    fireEvent.changeText(screen.getByLabelText('Another model'), 'opus');
    expect(screen.getByLabelText('Another model').props['value']).toBe('opus');
    fireEvent.press(choice('radio', 'Sonnet'));
    expect(screen.getByLabelText('Another model').props['value']).toBe('');
    press('Start');
    await waitFor(() => expect(started()).toHaveLength(1));
    expect(started()[0]?.targets).toEqual([
      { nodeId: 'desk', provider: 'claude', directory: '/code/clients/shop-api', model: 'sonnet' },
    ]);
  });

  test('two taps start one agent', async () => {
    const slow = createGate();
    hub.answer('post', '/agent-sessions', async () => {
      await slow.pass();
      return { items: [agents.session()] };
    });
    const app = await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    const start = screen.getByRole('button', { name: 'Start' });
    fireEvent.press(start);
    fireEvent.press(start);
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    slow.open();
    await waitFor(() => expect(app.getPathname()).not.toBe('/agents/start'));
    expect(started()).toHaveLength(1);
  });
});

describe('what is missing or wrong', () => {
  test('is said before anything is sent', async () => {
    await openStart();
    fireEvent.changeText(field(), '  \n ');
    press('Start');
    expect(screen.getByText('Write what the agent should do.')).toBeOnTheScreen();
    expect(screen.getByText('Pick a computer and a folder.')).toBeOnTheScreen();
    expect(started()).toEqual([]);
  });

  test('more folders than the hub takes at once are not sent', async () => {
    const directories = Array.from({ length: targetLimit + 1 }, (_, index) => `/code/${index}`);
    useLastStartStore.getState().remember(hub.url, {
      policy: 'ask',
      choices: { laptop: { provider: 'codex', directories, model: '' } },
    });
    await openStart();
    fireEvent.changeText(field(), prompt);
    press('Start 21 agents');
    expect(screen.getByText('Pick at most 20 folders at a time.')).toBeOnTheScreen();
    pick('/code/0');
    answerStarts();
    press('Start 20 agents');
    expect(await screen.findByText('20 of 20 started')).toBeOnTheScreen();
  });

  test('is shown as the hub said it, and the form stays', async () => {
    hub.fail('post', '/agent-sessions', 422, {
      detail: 'validation failed',
      errors: [{ location: 'body.targets[0].directory', message: 'must be absolute' }],
    });
    await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    press('Start');
    expect(await screen.findByText('Nothing was started')).toBeOnTheScreen();
    expect(screen.getByText(/must be absolute/)).toBeOnTheScreen();
    expect(field().props['value']).toBe(prompt);
  });

  test('a hub that does not answer may have started it, so that is said', async () => {
    await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    hub.reachable = false;
    press('Start');
    expect(await screen.findByText('Not confirmed')).toBeOnTheScreen();
    expect(screen.getByText(/Look at the list of agents before you start again/)).toBeOnTheScreen();
  });

  test('pressing again after a lost answer asks for the same agents, not for more', async () => {
    const keys: (string | null)[] = [];
    hub.respond('post', '/agent-sessions', ({ headers }) => {
      keys.push(headers.get('idempotency-key'));
      return problem(502, { detail: 'the answer got lost' });
    });
    const pressStart = async (times: number) => {
      press('Start');
      await waitFor(() => expect(keys).toHaveLength(times));
      expect(await screen.findByText('Not confirmed')).toBeOnTheScreen();
    };
    await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    await pressStart(1);
    await pressStart(2);
    fireEvent.changeText(field(), `${prompt} today`);
    await pressStart(3);
    const [first, second, third] = keys;
    expect(first).toMatch(/^[0-9A-Za-z_-]{8,64}$/);
    expect(second).toBe(first);
    expect(third).not.toBe(first);
  });

  test('a hub that failed on the way may have started some, so that is said', async () => {
    hub.fail('post', '/agent-sessions', 500, { detail: 'the database is away' });
    await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    press('Start');
    expect(await screen.findByText('Not confirmed')).toBeOnTheScreen();
    expect(screen.queryByText('Nothing was started')).toBeNull();
  });

  test('every computer that cannot be used says why and what to change', async () => {
    const reason = 'TSYN_TRUSTED_NODES has neither agent:server nor agent:server.example.ts.net';
    agents.known.nodes = [
      computer('away', { connected: false }),
      computer('server', {
        capabilities: [],
        withheldCapabilities: [{ capability: 'agent', reason }],
      }),
      computer('media', { capabilities: ['battery'] }),
      computer('attic', { capabilities: ['battery'] }),
      computer('bare', {
        capabilities: ['battery'],
        unavailableCapabilities: [{ capability: 'agent', reason: 'no coding agent is installed' }],
      }),
      computer('empty'),
      computer('slow'),
      computer('desk'),
    ];
    agents.known.providers = {
      ...agents.known.providers,
      problems: [{ nodeId: 'slow', message: 'the computer did not answer in time' }],
    };
    await openStart();
    for (const text of [
      'Not connected',
      'Not trusted by the hub',
      'Run ~/tsynapse/hub.sh trust agent:server on the computer of the hub.',
      'No coding agent is installed.',
      'No agent installed',
      'It said: the computer did not answer in time.',
    ]) {
      expect(screen.getByText(text)).toBeOnTheScreen();
    }
    expect(screen.getAllByText('Does not offer agents')).toHaveLength(2);
    expect(screen.getAllByText(/^Turn on "Agents" in the app/)).toHaveLength(1);
    const usable = screen
      .getAllByRole('checkbox')
      .map(({ props }) => props['aria-label'] as string);
    expect(usable).toEqual(['desk. Claude Code']);
  });

  test('no computer at all says how to add one', async () => {
    agents.known.nodes = [];
    await agents.open('/agents/start');
    expect(await screen.findByText('No computers yet')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Add a computer' })).toBeOnTheScreen();
  });
});

describe('a plan first', () => {
  const planSwitch = () => screen.getByRole('switch', { name: 'Plan first' });
  const letPlan = (...names: readonly string[]) => {
    const { providers } = agents.known;
    agents.known.providers = {
      ...providers,
      items: providers.items.map((item) => ({ ...item, plans: names.includes(item.nodeId) })),
    };
  };

  test('goes along with the start, and is remembered', async () => {
    answerStarts();
    letPlan('desk', 'laptop');
    const app = await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    expect(planSwitch()).not.toBeChecked();
    fireEvent.press(planSwitch());
    expect(planSwitch()).toBeChecked();
    press('Start');
    await waitFor(() => expect(started()[0]?.planFirst).toBe(true));
    await waitFor(() => expect(app.getPathname()).not.toBe('/agents/start'));
    expect(savedStarts()[hub.url]?.planFirst).toBe(true);
  });

  test('is not there for an agent that may only read, or without a computer that can', async () => {
    answerStarts();
    letPlan('desk');
    const app = await openStart();
    fireEvent.press(planSwitch());
    fireEvent.press(chosen('Ask me first'));
    fireEvent.press(choice('radio', /^Only read/));
    await agents.wait(1_000);
    expect(screen.queryByRole('switch', { name: 'Plan first' })).toBeNull();
    fireEvent.changeText(field(), prompt);
    pick(/^desk/);
    press('Start');
    await waitFor(() => expect(started()).toHaveLength(1));
    expect(started()[0]).not.toHaveProperty('planFirst');
    app.unmount();
    letPlan();
    await openStart();
    expect(screen.queryByRole('switch', { name: 'Plan first' })).toBeNull();
  });

  test('says which chosen computer is too old for it', async () => {
    letPlan('desk');
    await openStart();
    fireEvent.press(planSwitch());
    pick(/^desk/);
    expect(screen.queryByText(/Not possible with/)).toBeNull();
    pick(/^laptop/);
    expect(screen.getByText(/^Not possible with .* on laptop\. /)).toBeOnTheScreen();
  });
});

describe('the last choices', () => {
  test('come back the next time, without what was written', async () => {
    answerStarts();
    const app = await openStart();
    fireEvent.changeText(field(), prompt);
    pick(/^laptop/);
    pick('/sites');
    fireEvent.press(chosen('Ask me first'));
    fireEvent.press(choice('radio', /^Change files on its own/));
    press('Start');
    await waitFor(() => expect(app.getPathname()).not.toBe('/agents/start'));
    const saved = storage.getString(storageKeys.agentsLastStart);
    expect(saved).toContain('/sites');
    expect(saved).not.toContain('checkout');
    app.unmount();

    useLastStartStore.setState({ byHub: savedStarts() });
    await openStart();
    expect(field().props['value']).toBe('');
    expect(choice('checkbox', '/sites')).toBeChecked();
    expect(choice('checkbox', '/code')).not.toBeChecked();
    expect(chosen('Change files on its own')).toBeOnTheScreen();
  });

  test('leave out a computer or agent that is gone', async () => {
    useLastStartStore.getState().remember(hub.url, {
      policy: 'ask',
      choices: {
        desk: { provider: 'codex', directories: ['/home/me/projects'], model: '' },
        gone: { provider: 'claude', directories: ['/code'], model: '' },
      },
    });
    await openStart();
    expect(choice('checkbox', /^desk/)).not.toBeChecked();
    expect(screen.getByRole('button', { name: 'Start' })).toBeOnTheScreen();
  });

  test('are ignored when they are damaged', () => {
    const start = { policy: 'ask', choices: { desk: { provider: 'claude', model: '' } } };
    for (const damaged of [
      '{',
      'null',
      '[]',
      JSON.stringify({ [hub.url]: start }),
      JSON.stringify({ [hub.url]: { policy: 'everything', choices: {} } }),
    ]) {
      storage.set(storageKeys.agentsLastStart, damaged);
      expect(savedStarts()).toEqual({});
    }
  });
});

test('starting again keeps a computer that connects while the form is open', async () => {
  const { nodes, providers } = agents.known;
  const session = agents.session({ nodeId: 'laptop', provider: 'codex', directory: '/code' });
  agents.known.nodes = [computer('desk'), computer('laptop', { connected: false })];
  agents.known.providers = {
    ...providers,
    items: providers.items.filter(({ nodeId }) => nodeId === 'desk'),
  };
  await openStart(`/agents/start?from=${session.id}`);
  await hub.connect();
  expect(screen.getByText('Not connected')).toBeOnTheScreen();
  expect(screen.queryByRole('checkbox', { name: /^laptop/ })).toBeNull();
  Object.assign(agents.known, { nodes, providers });
  hub.publish({ type: 'node.updated', data: { nodeId: 'laptop' } });
  expect(await screen.findByRole('checkbox', { name: /^laptop/ })).toBeChecked();
  expect(choice('checkbox', '/code')).toBeChecked();
  expect(choice('checkbox', /^desk/)).not.toBeChecked();
});

test('a prompt that was not started is there again, and gone after the start', async () => {
  answerStarts();
  const { unmount } = await openStart();
  fireEvent.changeText(field(), prompt);
  unmount();
  await openStart();
  expect(field()).toHaveProp('value', prompt);
  pick(/^desk/);
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  await waitFor(() => expect(savedDrafts()).toEqual({}));
});

test('starting again takes the settings and the prompt of the session', async () => {
  answerStarts();
  const session = agents.session({
    nodeId: 'laptop',
    provider: 'codex',
    directory: '/code/blog',
    prompt,
    approvalPolicy: 'edit',
    model: 'small',
    state: 'stopped',
  });
  await openStart(`/agents/start?from=${session.id}`);
  press('Start');
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).toEqual({
    prompt,
    approvalPolicy: 'edit',
    targets: [{ nodeId: 'laptop', provider: 'codex', directory: '/code/blog', model: 'small' }],
  });
});
