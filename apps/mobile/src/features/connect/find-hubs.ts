import { Platform } from 'react-native';

import type { FoundHub } from '@/desktop/desktop-shell';
import { findShell } from '@/desktop/shell';
import { findHubProblem } from '@/hub/check-hub';

const likelyNames = ['tsynapse', 'hub'];
const patience = 4_000;

async function answersAs(name: string, signal: AbortSignal): Promise<FoundHub | undefined> {
  const address = `http://${name}:7420`;
  const problem = await findHubProblem(address, signal);
  return problem === undefined ? { name, address } : undefined;
}

async function askLikelyNames(): Promise<readonly FoundHub[]> {
  const search = new AbortController();
  const limit = setTimeout(() => search.abort(), patience);
  try {
    const answers = await Promise.allSettled(
      likelyNames.map((name) => answersAs(name, search.signal)),
    );
    return answers.flatMap((answer) => (answer.status === 'fulfilled' ? (answer.value ?? []) : []));
  } finally {
    clearTimeout(limit);
  }
}

export function canFindHubs(): boolean {
  return Platform.OS !== 'web' || findShell() !== undefined;
}

export async function findHubs(): Promise<readonly FoundHub[]> {
  const shell = findShell();
  try {
    return await (shell ? shell.findHubs() : askLikelyNames());
  } catch {
    return [];
  }
}
