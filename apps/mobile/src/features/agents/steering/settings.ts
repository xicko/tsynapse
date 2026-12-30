import { t } from '@lingui/core/macro';
import type { AgentProvider, AgentSession, ChangeAgentSettingsInputBody } from '@tsynapse/api';

import { insteadOfAutoInShort, policies, policyNames, type ApprovalPolicy } from '../names';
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

export type Permission = {
  readonly kind: ApprovalPolicy | 'everything';
  readonly word: string;
  readonly words: string;
  readonly isUnusual: boolean;
};

export function permissionOf(session: AgentSession): Permission {
  if (session.withoutChecks) {
    const words = t`Everything allowed`;
    return { kind: 'everything', word: t`Everything`, words, isUnusual: true };
  }
  const kind = session.runningPolicy ?? session.approvalPolicy;
  const { name, word } = policyNames(kind);
  const instead = insteadOfAutoInShort(session);
  return { kind, word, words: instead ?? name, isUnusual: instead !== undefined };
}

export function modelInShort(session: AgentSession, provider: AgentProvider | undefined) {
  const model = modelOf(session, provider) || t`Default model`;
  return { model, words: [model, effortInShort(session)].filter(Boolean).join(' · ') };
}
