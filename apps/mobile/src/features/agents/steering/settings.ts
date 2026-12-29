import { t } from '@lingui/core/macro';
import type { AgentProvider, AgentSession, ChangeAgentSettingsInputBody } from '@tsynapse/api';

import { insteadOfAutoInShort, policies, policyInShort, type ApprovalPolicy } from '../names';
import { effortInShort, modelOf } from '../running-model';

export type Settings = {
  readonly model: string;
  readonly effort: string;
  readonly policy: ApprovalPolicy;
};

const fromLeastToMost: readonly ApprovalPolicy[] = ['read_only', 'ask', 'edit', 'auto'];

export function settingsOf({ model = '', effort = '', approvalPolicy }: AgentSession): Settings {
  return { model, effort, policy: approvalPolicy };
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
    message: t`${explanation} This session began with “${{ title: titleOf(begun) }}”.`,
    confirmLabel: t`Allow it`,
    icon: 'agree',
    because: 'access',
  } as const;
}

export function inShort(session: AgentSession, provider: AgentProvider | undefined): string {
  const instead = session.withoutChecks ? t`Everything allowed` : insteadOfAutoInShort(session);
  return [
    instead,
    modelOf(session, provider) || t`Default model`,
    effortInShort(session),
    instead ? undefined : policyInShort(session.approvalPolicy),
  ]
    .filter(Boolean)
    .join(' · ');
}
