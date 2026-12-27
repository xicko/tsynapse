import { t } from '@lingui/core/macro';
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
  return node.os.toLowerCase() === 'windows'
    ? t`Turn on "Sleep and shut down" in the app on ${displayName}. Or run this command in PowerShell as administrator.`
    : t`Turn on "Sleep and shut down" in the app on ${displayName}. Or run this command there.`;
}
