import type { Node } from '@tsynapse/api';

import { commandToTurnOn } from './turn-on';

const node: Node = {
  id: 'desk',
  name: 'desk.example.test',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '1',
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
  capabilities: ['battery', 'wake'],
  withheldCapabilities: [],
};

test('the command keeps what the computer has, also what it cannot do now', () => {
  expect(
    commandToTurnOn({
      ...node,
      capabilities: ['battery', 'backup', 'wake'],
      withheldCapabilities: [{ capability: 'terminal', reason: 'not trusted' }],
      unavailableCapabilities: [{ capability: 'adb', reason: 'adb was not found' }],
    }),
  ).toBe('~/.local/bin/tsyn install --capabilities battery,wake,adb,terminal,power');
});

test('a Windows computer gets the command for PowerShell', () => {
  expect(commandToTurnOn({ ...node, os: 'windows' })).toBe(
    '& "$env:LOCALAPPDATA\\Programs\\tsynapse\\tsyn.exe" install --capabilities battery,wake,power',
  );
});
