import { t } from '@lingui/core/macro';
import { FieldNote } from '@tsynapse/ui';

import type { RuleDraft, RuleField, RuleProblems } from './rule-draft';
import { type RuleTargets } from './rule-targets';

export type RuleFieldsProps = {
  readonly draft: RuleDraft;
  readonly targets: RuleTargets;
  readonly problems: RuleProblems;
  readonly onChange: (part: Partial<RuleDraft>, ...fields: readonly RuleField[]) => void;
};

type NothingProps = { readonly error: string | undefined; readonly children: string };

export function Nothing({ error, children }: NothingProps) {
  return <FieldNote hint={children} error={error && children} />;
}

export const noJobs = t`There is no job yet. Make one under Schedules first.`;
export const everywhere = 'any';
