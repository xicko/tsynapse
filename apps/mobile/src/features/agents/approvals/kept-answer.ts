import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';

import { kindOf } from './asked-kind';

type KeptAnswer = {
  readonly waits: string;
  readonly waitsForComputer: string;
  readonly goesOut: (computer: string) => string;
  readonly cameTooLate: string;
  readonly wasNotNeeded: string;
};

const yes: KeptAnswer = {
  waits: t`Your yes waits`,
  waitsForComputer: t`Your yes waits for the computer`,
  goesOut: (computer) => t`Your yes goes out when ${computer} is back`,
  cameTooLate: t`Your yes came too late`,
  wasNotNeeded: t`Your yes was not needed any more`,
};

const no: KeptAnswer = {
  waits: t`Your no waits`,
  waitsForComputer: t`Your no waits for the computer`,
  goesOut: (computer) => t`Your no goes out when ${computer} is back`,
  cameTooLate: t`Your no came too late`,
  wasNotNeeded: t`Your no was not needed any more`,
};

const change: KeptAnswer = {
  waits: t`Your change waits`,
  waitsForComputer: t`Your change waits for the computer`,
  goesOut: (computer) => t`Your change goes out when ${computer} is back`,
  cameTooLate: t`Your change came too late`,
  wasNotNeeded: t`Your change was not needed any more`,
};

const answer: KeptAnswer = {
  waits: t`Your answer waits`,
  waitsForComputer: t`Your answer waits for the computer`,
  goesOut: (computer) => t`Your answer goes out when ${computer} is back`,
  cameTooLate: t`Your answer came too late`,
  wasNotNeeded: t`Your answer was not needed any more`,
};

export function keptAnswerOf(approval: AgentApproval): KeptAnswer {
  const { decision, reason } = approval.keptAnswer ?? {};
  const kind = kindOf(approval);
  if (kind === 'plan' && decision === 'deny' && reason) return change;
  if (decision === 'deny') return no;
  return kind === 'question' ? answer : yes;
}
