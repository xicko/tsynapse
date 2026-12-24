import type { Device, Node } from '@tsynapse/api';

const chosenElsewhere = new Set(['backup']);

const programs = {
  windows: '& "$env:LOCALAPPDATA\\Programs\\tsynapse\\tsyn.exe"',
  others: '~/.local/bin/tsyn',
};

export function commandToTurnOn(node: Node): string {
  const lacking = [...(node.unavailableCapabilities ?? []), ...node.withheldCapabilities];
  const known = [...node.capabilities, ...lacking.map(({ capability }) => capability)];
  const kept = [...new Set(known)].filter((capability) => !chosenElsewhere.has(capability));
  const isWindows = node.os.toLowerCase() === 'windows';
  const program = isWindows ? programs.windows : programs.others;
  return `${program} install --capabilities ${[...kept, 'power'].join(',')}`;
}

export function howToTurnOn({ displayName }: Device, node: Node): string {
  const place = node.os.toLowerCase() === 'windows' ? 'in PowerShell as administrator' : 'there';
  return `With the desktop app on ${displayName}, turn on "Sleep and shut down from other devices" in its settings. Without it, run this command ${place}. Its tsyn has to be as new as the hub.`;
}
