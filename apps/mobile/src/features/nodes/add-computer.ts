import type { components } from '@tsynapse/api';
import { Platform } from 'react-native';

export type InstallCommands = components['schemas']['Commands'];
export type ComputerSystem = 'unix' | 'windows';

const withShell = '--capabilities battery,wake,adb,power,terminal';

export function systemOfThisBrowser(): ComputerSystem {
  const isWindows = Platform.OS === 'web' && navigator.userAgent.includes('Windows');
  return isWindows ? 'windows' : 'unix';
}

export function commandFor(
  commands: InstallCommands,
  system: ComputerSystem,
  allowsShell: boolean,
): string {
  if (!allowsShell) return commands[system];
  if (system === 'unix') return `${commands.unix} -s -- ${withShell}`;
  return commands.windows.replace(/ \}$/, ` ${withShell} }`);
}
