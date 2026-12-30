import type { components } from '@tsynapse/api';
import { Platform } from 'react-native';

export type InstallCommands = components['schemas']['Commands'];
export type ComputerSystem = 'unix' | 'windows';

const usual = ['battery', 'wake', 'adb', 'power'];
const needsMore: ReadonlySet<string> = new Set(['agent', 'files', 'notifications', 'backup']);
const homeFolder =
  /^(?:\/home\/[^/]+|\/Users\/[^/]+|\/root|[A-Za-z]:[\\/]Users[\\/][^\\/]+)[\\/]+(?=.)/;
const plainPath = /^[\p{L}\p{N} ._/-]+$/u;

export type Offered = {
  readonly capabilities: readonly string[];
  readonly folders: readonly string[];
};

export const nothingMore: Offered = { capabilities: [], folders: [] };
export const itsShell: Offered = { capabilities: ['terminal'], folders: [] };

export function atHome(folder: string): string | undefined {
  if (!homeFolder.test(folder)) return undefined;
  const inside = folder.replace(homeFolder, '').replaceAll('\\', '/');
  return plainPath.test(inside) ? `~/${inside}` : undefined;
}

export function offeredBy(
  capabilities: readonly string[],
  agentFolders: readonly string[],
): Offered {
  const folders = [...new Set(agentFolders.map(atHome))].filter((folder) => folder !== undefined);
  const simple = capabilities.filter((name) => !needsMore.has(name));
  const hasAgents = capabilities.includes('agent') && folders.length > 0;
  return {
    capabilities: hasAgents ? [...simple, 'agent'] : simple,
    folders: hasAgents ? folders : [],
  };
}

export const moreThanUsual = ({ capabilities }: Offered) =>
  capabilities.filter((name) => !usual.includes(name));

function optionsFor(offered: Offered): string {
  const more = moreThanUsual(offered);
  if (more.length === 0) return '';
  const named = `--capabilities ${[...usual, ...more].join(',')}`;
  return offered.folders.length > 0
    ? `${named} --agent-roots '${offered.folders.join(',')}'`
    : named;
}

export function systemOfThisBrowser(): ComputerSystem {
  const isWindows = Platform.OS === 'web' && navigator.userAgent.includes('Windows');
  return isWindows ? 'windows' : 'unix';
}

export function commandFor(
  commands: InstallCommands,
  system: ComputerSystem,
  offered: Offered,
): string {
  return commandWith(commands, system, optionsFor(offered));
}

export function commandWith(
  commands: InstallCommands,
  system: ComputerSystem,
  options: string,
): string {
  if (!options) return commands[system];
  if (system === 'unix') return `${commands.unix} -s -- ${options}`;
  return commands.windows.replace(/ \}$/, () => ` ${options} }`);
}
