import { commandFor } from './add-computer';

const commands = { unix: 'check && fetch | sh', windows: "check { run ('address'))) }" };

test('the usual command is the one of the hub', () => {
  expect(commandFor(commands, 'unix', false)).toBe(commands.unix);
  expect(commandFor(commands, 'windows', false)).toBe(commands.windows);
});

test('offering the shell names all capabilities where the script reads them', () => {
  expect(commandFor(commands, 'unix', true)).toBe(
    'check && fetch | sh -s -- --capabilities battery,wake,adb,power,terminal',
  );
  expect(commandFor(commands, 'windows', true)).toBe(
    "check { run ('address'))) --capabilities battery,wake,adb,power,terminal }",
  );
});
