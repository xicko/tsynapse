import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';

import { actionOf } from '../sessions/steps/step-actions';

import { isCut, requestSize } from './request';

const nameOfTheFirst = /^command: /;

export function askedInWords({ summary }: AgentApproval): string {
  return revealHidden(summary.replace(nameOfTheFirst, '')) || t`The request has no arguments.`;
}

export function isAnsweredHere(approval: AgentApproval): boolean {
  const { summary, tool, worker } = approval;
  return (
    worker === undefined &&
    !isCut(summary) &&
    requestSize(revealHidden(summary)) === undefined &&
    actionOf({ tool }) !== 'edit'
  );
}
