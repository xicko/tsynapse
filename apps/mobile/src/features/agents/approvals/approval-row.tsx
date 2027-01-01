import type { AgentApproval } from '@tsynapse/api';

import { openApproval } from '../open-agent';
import { SlimRow } from '../slim-row';

import { actions } from './approval-card';
import { useAskedWords } from './asked-words';
import { keptAnswerOf } from './kept-answer';

type ApprovalRowProps = {
  readonly approval: AgentApproval;
  readonly shown?: boolean | undefined;
};

export function ApprovalRow({ approval, shown }: ApprovalRowProps) {
  const { computer, kind, title, label, asked, left } = useAskedWords(approval);
  const kept = approval.keptAnswer ? keptAnswerOf(approval).waits : undefined;
  return (
    <SlimRow
      name={title}
      label={label}
      description={`${asked}. ${left}`}
      state={{ label: kept ?? actions[kind], color: kept ? '$textMuted' : '$warningText' }}
      saysState
      text={[computer, asked].filter(Boolean).join(' · ')}
      when={left}
      shown={shown}
      onPress={() => openApproval(approval.id)}
    />
  );
}
