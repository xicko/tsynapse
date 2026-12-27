import { t } from '@lingui/core/macro';
import type { AgentProvider, AgentSession } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';

import { effortName } from './efforts';
import { policyInShort, providerName } from './names';

type Offered = Pick<AgentProvider, 'models'> | undefined;

const withoutEffort = 'none';
const extension = /\[([^\]]+)\]$/;
const addition = /^(?:latest|\d{8}|v\d+(?::\d+)?)$/;
const versionPart = /^\d{1,2}$/;
const familyPart = /^[a-z]+$/;
const gptDate = /-\d{4}-\d{2}-\d{2}$/;

const capitalized = (word: string) => `${word.charAt(0).toUpperCase()}${word.slice(1)}`;

function claudeName(id: string): string | undefined {
  const [, plain] = /(?:^|[./])claude-([a-z0-9:@-]+)$/.exec(id) ?? [];
  const parts = plain?.split(/[-@]/).filter((part) => !addition.test(part)) ?? [];
  const version = parts.filter((part) => versionPart.test(part));
  const [family, ...others] = parts.filter((part) => !versionPart.test(part));
  if (!family || others.length > 0 || version.length === 0 || !familyPart.test(family)) {
    return undefined;
  }
  return `${capitalized(family)} ${version.join('.')}`;
}

function gptName(id: string): string | undefined {
  const [, version, more = ''] =
    /^gpt-(\d[a-z0-9.]*)((?:-[a-z]+)*)$/.exec(id.replace(gptDate, '')) ?? [];
  if (!version) return undefined;
  return [`GPT-${version}`, ...more.split('-').filter(Boolean).map(capitalized)].join(' ');
}

export function modelName(id: string, provider?: Offered): string {
  const offered = provider?.models?.find((model) => model.id === id)?.name;
  if (offered && offered !== id) return revealHidden(offered);
  const plain = id.replace(extension, '');
  const name = claudeName(plain) ?? gptName(plain);
  const more = extension.exec(id)?.[1]?.toUpperCase();
  if (!name) return revealHidden(id);
  return more ? `${name} (${revealHidden(more)})` : name;
}

export function namedModels(models: NonNullable<AgentProvider['models']>) {
  const named = models.map(({ id }) => ({ id, name: modelName(id, { models }) }));
  const isClear = (wanted: string) => named.filter(({ name }) => name === wanted).length === 1;
  return named.map(({ id, name }) => ({ id, name: isClear(name) ? name : revealHidden(id) }));
}

export function modelOf({ model, runningModel }: AgentSession, provider?: Offered): string {
  return modelName(runningModel ?? model ?? '', provider);
}

export function effortInShort({ effort, runningEffort }: AgentSession): string {
  const known = runningEffort ?? effort ?? '';
  return known === '' || known === withoutEffort ? '' : effortName(known);
}

export function effortOf(session: AgentSession): string {
  const name = effortInShort(session);
  return name && t`${name} effort`;
}

export function agentWords(session: AgentSession, provider?: Offered): string {
  return [
    providerName(session.provider),
    modelOf(session, provider),
    effortOf(session),
    policyInShort(session.approvalPolicy),
  ]
    .filter(Boolean)
    .join(', ');
}
