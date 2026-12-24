import type { AgentProvider, AgentSession, ChangeAgentSettingsInputBody } from '@tsynapse/api';

import { policies, policyInShort, type ApprovalPolicy } from '../names';
import { revealHidden } from '../text/plain-text';

export type Settings = {
  readonly model: string;
  readonly effort: string;
  readonly policy: ApprovalPolicy;
};

const effortNames: Readonly<Record<string, string>> = { xhigh: 'Extra high' };

const fromLeastToMost: readonly ApprovalPolicy[] = ['read_only', 'ask', 'edit'];

export function settingsOf({ model = '', effort = '', approvalPolicy }: AgentSession): Settings {
  return { model, effort, policy: approvalPolicy };
}

export function effortName(effort: string): string {
  return effortNames[effort] ?? `${effort.charAt(0).toUpperCase()}${effort.slice(1)}`;
}

export function effortsFor(
  { models = [], efforts = [] }: AgentProvider,
  model: string,
): readonly string[] {
  return models.find(({ id }) => id === model)?.efforts ?? efforts;
}

export function fittingEffort(effort: string, efforts: readonly string[]): string {
  if (effort === '' || efforts.length === 0 || efforts.includes(effort)) return effort;
  return efforts[efforts.length - 1] ?? effort;
}

export function changesTo(session: AgentSession, wanted: Settings): ChangeAgentSettingsInputBody {
  const { model, effort, policy } = settingsOf(session);
  return {
    ...(wanted.model.trim() && wanted.model.trim() !== model ? { model: wanted.model.trim() } : {}),
    ...(wanted.effort && wanted.effort !== effort ? { effort: wanted.effort } : {}),
    ...(wanted.policy === policy ? {} : { approvalPolicy: wanted.policy }),
  };
}

export function policiesFor({ planning = false }: AgentSession) {
  return planning ? policies.filter(({ value }) => value !== 'read_only') : policies;
}

export function goesBeyond(policy: ApprovalPolicy, begun: ApprovalPolicy): boolean {
  return fromLeastToMost.indexOf(policy) > fromLeastToMost.indexOf(begun);
}

export function questionBefore(policy: ApprovalPolicy, begun: ApprovalPolicy) {
  const titleOf = (wanted: ApprovalPolicy) =>
    policies.find(({ value }) => value === wanted)?.title ?? wanted;
  const explanation = policies.find(({ value }) => value === policy)?.explanation ?? '';
  return {
    title: `${titleOf(policy)}?`,
    message: `${explanation} This session began with “${titleOf(begun)}”.`,
    confirmLabel: 'Allow it',
  };
}

export function inShort(session: AgentSession, provider: AgentProvider | undefined): string {
  const { model, effort, policy } = settingsOf(session);
  const name = provider?.models?.find(({ id }) => id === model)?.name ?? model;
  return [
    revealHidden(name) || 'Default model',
    ...(effort ? [`${effortName(effort)} effort`] : []),
    policyInShort(policy),
  ].join(' · ');
}
