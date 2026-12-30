import type { MakeProjectInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const press = async (name: string) => fireEvent.press(await screen.findByRole('button', { name }));
const made = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-projects')
    .map(({ body }) => body as MakeProjectInputBody);

async function openForm(offers: readonly string[] = ['new_folder']) {
  agents.known.providers = {
    problems: [],
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.2.0',
        directories: ['/code/notes', '/code'],
        offers: [...offers],
      },
    ],
  };
  await agents.open('/agents/start');
  await screen.findByLabelText('What should it do?');
  fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));
}

beforeEach(() => {
  hub.answer('get', '/agent-folders', () => ({
    complete: true,
    items: [{ path: '/code/notes' }, { path: '/code/shop' }],
  }));
  hub.answer('post', '/agent-projects', ({ body }) => {
    const { name, nodeId, directory } = body as MakeProjectInputBody;
    const none = { total: 0, atWork: 0 };
    return {
      nodeId,
      directory,
      project: {
        id: '0197a000-0000-7000-8000-000000000900',
        kind: 'folder',
        name,
        workers: none,
        others: none,
        computers: [],
        updatedAt: '2026-01-02T03:04:05Z',
      },
    };
  });
});

test('a project in a new folder is made with a repository, and its folder is chosen', async () => {
  await openForm();
  await press('New project');
  fireEvent.changeText(await screen.findByLabelText('Name'), 'The shop');
  await waitFor(() =>
    expect(screen.getByLabelText('Path of the new folder').props['value']).toBe('/code/The-shop'),
  );
  await press('Make the project');
  await waitFor(() =>
    expect(made()).toEqual([
      {
        name: 'The shop',
        nodeId: 'desk',
        directory: '/code/The-shop',
        new: true,
        repository: true,
      },
    ]),
  );
  expect(await screen.findByRole('checkbox', { name: '/code/The-shop' })).toBeChecked();
  expect(screen.getByRole('checkbox', { name: '/code' })).not.toBeChecked();
});

test('the folder of a project where no agent worked yet stays in the form', async () => {
  hub.answer('get', '/agent-new-folders', {
    items: [
      { nodeId: 'desk', directory: '/code/newer', madeAt: '2026-01-03T00:00:00Z' },
      { nodeId: 'desk', directory: '/code/older', madeAt: '2026-01-02T00:00:00Z' },
      { nodeId: 'server', directory: '/srv/other', madeAt: '2026-01-04T00:00:00Z' },
    ],
  });
  await openForm();
  await screen.findByRole('checkbox', { name: '/code/newer' });
  expect(
    screen.getAllByText(/^\/(code|srv)/).map(({ props }) => String(props['children'])),
  ).toEqual(['/code/notes', '/code', '/code/newer', '/code/older']);
});

test('an older hub that knows no new folders leaves the form as it was', async () => {
  hub.fail('get', '/agent-new-folders', 404, { detail: 'not found' });
  await openForm();
  expect(await screen.findByRole('checkbox', { name: '/code/notes' })).toBeOnTheScreen();
  expect(screen.queryByText(/did not load/)).toBeNull();
});

test('a project in an existing folder makes nothing there', async () => {
  await openForm();
  await press('New project');
  fireEvent.changeText(await screen.findByLabelText('Name'), 'Notes');
  fireEvent.press(screen.getByRole('radio', { name: 'Existing folder' }));
  await press('Make the project');
  expect(await screen.findByText('Choose a folder.')).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('checkbox', { name: '/code/shop' }));
  await press('Make the project');
  await waitFor(() =>
    expect(made()).toEqual([{ name: 'Notes', nodeId: 'desk', directory: '/code/shop' }]),
  );
});

test('what the computer refuses is said in the sheet, which stays', async () => {
  hub.fail('post', '/agent-projects', 422, { detail: 'there is something at /code/shop already' });
  await openForm();
  await press('New project');
  fireEvent.changeText(await screen.findByLabelText('Name'), 'shop');
  await press('Make the project');
  expect(await screen.findByText(/there is something at \/code\/shop already/i)).toBeOnTheScreen();
  expect(screen.getByLabelText('Name').props['value']).toBe('shop');
});

test('a hub that cannot make a project yet says what it needs', async () => {
  hub.fail('post', '/agent-projects', 405, { detail: 'POST is not allowed here' });
  await openForm();
  await press('New project');
  fireEvent.changeText(await screen.findByLabelText('Name'), 'shop');
  await press('Make the project');
  expect(await screen.findByText('The hub needs an update for this.')).toBeOnTheScreen();
  expect(screen.queryByText(/not allowed here/)).toBeNull();
});

test('a computer that cannot make a folder does not offer it', async () => {
  await openForm([]);
  expect(await screen.findByRole('button', { name: 'Another folder or model' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'New project' })).toBeNull();
});
