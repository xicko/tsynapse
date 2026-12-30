import type { AgentSession } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';

import { folderName } from './names';

const longest = 80;
const address = /\bhttps?:\/\/\S*?([^/\s?#]+)\/?(?:[?#]\S*)?(?=[\s,;)]|$)/gu;
const mark = /^(?:[#>*-]+|\d+\.)\s+/u;

type Named = Pick<
  AgentSession,
  'title' | 'suggestedTitle' | 'prompt' | 'provider' | 'directory' | 'begunBy'
>;

const automaticName = ({ provider, directory }: Named) =>
  [provider, folderName(directory)].join(' in ');

export const isUnnamed = (session: Named) => session.title === automaticName(session);

export const usualName = (session: Named) =>
  revealHidden(nameFromWork(session) || automaticName(session));

export const nameFromWork = ({ suggestedTitle, prompt }: Named) =>
  suggestedTitle ?? firstWords(prompt);

export function firstWords(prompt: string): string {
  const lines = prompt.split('\n').map((line) => line.trim());
  const line = (lines.find((one) => /[\p{L}\p{N}]/u.test(one)) ?? '')
    .replace(mark, '')
    .replaceAll(address, '$1');
  if (line.length <= longest) return line;
  const cut = line.slice(0, longest);
  return `${cut.slice(0, Math.max(cut.lastIndexOf(' '), longest / 2)).trimEnd()}…`;
}

export const sessionName = (session: Named) =>
  isUnnamed(session) && session.begunBy === undefined
    ? usualName(session)
    : revealHidden(session.title);
