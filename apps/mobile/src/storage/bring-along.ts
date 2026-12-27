import { isRecord } from './is-record';
import { storage, storageKeys } from './storage';

const namedByHub = [
  storageKeys.agentsSeen,
  storageKeys.agentsLastStart,
  storageKeys.agentsLastLooks,
  storageKeys.agentsAnswerer,
  storageKeys.terminalFolders,
];

type Move = { readonly from: string; readonly to: string };

function movedName(name: string, { from, to }: Move): string | undefined {
  const rest = name.slice(from.length);
  return name.startsWith(from) && /^(?:[/ ]|$)/.test(rest) ? to + rest : undefined;
}

function read(key: string): Readonly<Record<string, unknown>> | undefined {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? 'null');
    return isRecord(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

function moveKey(key: string, move: Move): void {
  const start = key.indexOf('/') + 1;
  const name = movedName(key.slice(start), move);
  const value = storage.getString(key);
  if (name === undefined || value === undefined) return;
  const target = key.slice(0, start) + name;
  const there = storage.getString(target);
  storage.set(target, value);
  if (there === undefined) storage.delete(key);
  else storage.set(key, there);
}

function moveItem(key: string, { from, to }: Move): void {
  const item = read(key);
  if (item?.['hubUrl'] === from) storage.set(key, JSON.stringify({ ...item, hubUrl: to }));
}

function moveNames(key: string, move: Move): void {
  const entries = Object.entries(read(key) ?? {});
  const moved = entries.flatMap(([name, value]) => {
    const target = movedName(name, move);
    return target === undefined ? [] : [[target, value] as const];
  });
  if (moved.length === 0) return;
  const others = entries.filter(([name]) => movedName(name, move) === undefined);
  storage.set(key, JSON.stringify(Object.fromEntries([...others, ...moved])));
}

export function bringAlong(from: string, to: string): void {
  const move: Move = { from, to };
  for (const key of storage.getAllKeys().filter((name) => name.includes('/'))) {
    moveItem(key, move);
    moveKey(key, move);
  }
  moveItem(storageKeys.remoteMemory, move);
  for (const key of namedByHub) moveNames(key, move);
}
