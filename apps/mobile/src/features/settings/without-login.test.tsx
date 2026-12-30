import { confirm } from '@tsynapse/ui';

import type { DesktopState } from '@/desktop/desktop-shell';
import { openSheet } from '@/sheets/open-sheet';
import initialState from '@/testing/desktop-state.json';
import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { DesktopSettings } from './desktop-settings';
import { optionsOf } from './without-login';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));
jest.mock('@/sheets/open-sheet', () => ({ openSheet: jest.fn() }));
jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const answer = jest.mocked(confirm);
const opened = jest.mocked(openSheet);
const hub = installFakeHub();
const shell = installFakeShell();
const question = expect.objectContaining({ title: 'Also before somebody logs in?' }) as object;

beforeEach(() => {
  answer.mockReset();
  opened.mockReset();
  hub.answer('get', '/nodes', { items: [] });
});

async function open(state: Parameters<typeof shell.show>[0]) {
  renderWithHub(hub, <DesktopSettings />);
  await shell.show({ node: true, wake: true, adb: false, power: false, ...state });
}

test('on Windows the first shell asks once, and a yes shows the command with what is on', async () => {
  answer.mockResolvedValue(true);
  await open({ system: 'windows' });
  expect(answer).not.toHaveBeenCalled();
  await shell.show({ terminal: true });
  expect(answer).toHaveBeenCalledWith(question);
  expect(opened).toHaveBeenCalledWith('add-computer-sheet', {
    system: 'windows',
    displayName: 'This computer',
    options: '--capabilities battery,wake,terminal',
  });
  await shell.show({ agent: true });
  expect(answer).toHaveBeenCalledTimes(1);
});

test('the command names the folders of agents and of received files', () => {
  const state = {
    ...(initialState as DesktopState),
    ...{ wake: false, adb: false, power: false, folders: false, explorer: true },
    agent: true,
    agentFolders: ['C:\\Users\\ann\\My code', "D:\\it's", 'D:\\src'],
    receiveFolder: 'C:\\Users\\ann\\In',
  };
  expect(optionsOf(state)).toBe(
    "--capabilities battery,agent,files,explorer --agent-roots 'C:\\Users\\ann\\My code,D:\\src' --receive-dir 'C:\\Users\\ann\\In'",
  );
});

test('a no opens nothing', async () => {
  answer.mockResolvedValue(false);
  await open({ system: 'windows' });
  await shell.show({ receiveFolder: 'C:\\In' });
  expect(answer).toHaveBeenCalledWith(question);
  expect(opened).not.toHaveBeenCalled();
});

test.each([
  ['another system', { system: 'linux' }],
  ['a computer that offers agents already', { system: 'windows', agent: true }],
] as const)('%s is asked nothing', async (_, state) => {
  await open(state);
  await shell.show({ terminal: true });
  expect(answer).not.toHaveBeenCalled();
});
