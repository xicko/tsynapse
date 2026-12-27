import { parseCommand } from './parse-command';

export const mostRecentCommands = 50;
const mostOffered = 10;
const mostMatching = 6;

export type RecentCommand = {
  readonly text: string;
  readonly deviceIds: readonly string[];
};

const secrets: readonly RegExp[] = [
  /\binput\b.*\b(text|keyevent|keycombination)\b/i,
  /\blocksettings\b/i,
  /pass(word|wd|phrase|code|key)|token|secret|credential|api[-_ ]?key|bearer|authorization/i,
  /\bpin\b/i,
  /\b((add|connect)-network|add-suggestion|start-softap)\b/i,
  /:\/\/[^\s/]*@/,
  /\s(-u|--user)[\s=]+\S*:/,
];

export function mayHoldSecret(text: string): boolean {
  const { words = [] } = parseCommand(text);
  const readings = [text, words.join(' ')].map((reading) => reading.replace(/\s+/g, ' '));
  return readings.some((reading) => secrets.some((secret) => secret.test(reading)));
}

export function withCommand(
  commands: readonly RecentCommand[],
  text: string,
  deviceId: string,
): readonly RecentCommand[] {
  if (mayHoldSecret(text)) return commands;
  const before = commands.find((command) => command.text === text)?.deviceIds ?? [];
  const deviceIds = [deviceId, ...before.filter((id) => id !== deviceId)];
  const others = commands.filter((command) => command.text !== text);
  return [{ text, deviceIds }, ...others].slice(0, mostRecentCommands);
}

export function withForgotten(
  commands: readonly RecentCommand[],
  before: readonly RecentCommand[],
): readonly RecentCommand[] {
  const known = new Map(commands.map((command) => [command.text, command]));
  const older = before.map((command) => known.get(command.text) ?? command);
  const newer = commands.filter(({ text }) => !before.some((command) => command.text === text));
  return [...newer, ...older].slice(0, mostRecentCommands);
}

export function isLostBy(next: string, typed: string, commands: readonly RecentCommand[]): boolean {
  const wanted = typed.trim();
  if (next.toLowerCase().includes(wanted.toLowerCase())) return false;
  return !commands.some(({ text }) => text === wanted);
}

export function commandsOn(
  commands: readonly RecentCommand[],
  deviceId: string,
): readonly RecentCommand[] {
  return commands.filter(({ deviceIds }) => deviceIds.includes(deviceId));
}

export function suggestionsFor(
  commands: readonly RecentCommand[],
  deviceId: string,
  typed: string,
): readonly string[] {
  const here = commandsOn(commands, deviceId);
  const wanted = typed.trim().toLowerCase();
  if (wanted === '') return here.slice(0, mostOffered).map(({ text }) => text);
  const elsewhere = commands.filter((command) => !here.includes(command));
  return [...here, ...elsewhere]
    .map(({ text }) => text)
    .filter((text) => text.toLowerCase().includes(wanted) && text !== typed.trim())
    .slice(0, mostMatching);
}

export function readCommands(value: unknown): readonly RecentCommand[] {
  if (!Array.isArray(value)) return [];
  return value
    .flatMap((entry: unknown): readonly RecentCommand[] => {
      const { text, deviceIds } = (entry ?? {}) as Partial<Record<string, unknown>>;
      if (typeof text !== 'string' || text === '' || !Array.isArray(deviceIds)) return [];
      return [{ text, deviceIds: deviceIds.filter((id) => typeof id === 'string') }];
    })
    .slice(0, mostRecentCommands);
}
