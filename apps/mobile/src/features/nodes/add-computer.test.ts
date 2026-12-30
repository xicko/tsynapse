import { atHome, commandFor, itsShell, nothingMore, offeredBy } from './add-computer';

const commands = { unix: 'check && fetch | sh', windows: "check { run ('address'))) }" };

test('the usual command is the one of the hub', () => {
  expect(commandFor(commands, 'unix', nothingMore)).toBe(commands.unix);
  expect(commandFor(commands, 'windows', nothingMore)).toBe(commands.windows);
});

test('offering the shell names all capabilities where the script reads them', () => {
  expect(commandFor(commands, 'unix', itsShell)).toBe(
    'check && fetch | sh -s -- --capabilities battery,wake,adb,power,terminal',
  );
  expect(commandFor(commands, 'windows', itsShell)).toBe(
    "check { run ('address'))) --capabilities battery,wake,adb,power,terminal }",
  );
});

test('a computer like another one offers the same, with its folders for agents', () => {
  const capabilities = ['battery', 'terminal', 'agent', 'files', 'folders'];
  const offered = offeredBy(capabilities, ['/Users/ann/My code', '/srv/code']);
  expect(commandFor(commands, 'unix', offered)).toBe(
    "check && fetch | sh -s -- --capabilities battery,wake,adb,power,terminal,folders,agent --agent-roots '~/My code'",
  );
  expect(offeredBy(capabilities, ['/srv/code'])).toEqual({
    capabilities: ['battery', 'terminal', 'folders'],
    folders: [],
  });
});

test.each([
  ['/home/ann/code', '~/code'],
  ['C:\\Users\\ann\\Work\\code', '~/Work/code'],
  ['/Users/ann/Миний код', '~/Миний код'],
  ['/home/ann', undefined],
  ['/srv/code', undefined],
  ["/home/ann/it's", undefined],
  ['/home/ann/$(id)', undefined],
  ['/home/ann/a,b', undefined],
])('the folder %s is %s on another computer', (folder, wanted) => {
  expect(atHome(folder)).toBe(wanted);
});
