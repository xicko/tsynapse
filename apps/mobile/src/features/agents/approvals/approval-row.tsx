import type { AgentApproval } from '@tsynapse/api';

import { ComputerMark } from '@/features/devices/computer-mark';

import { openApproval } from '../open-agent';
import { StateLine } from '../session-state';
import { SlimRow } from '../slim-row';

import { actions } from './approval-card';
import { useAskedWords } from './asked-words';
import { keptAnswerOf } from './kept-answer';

type ApprovalRowProps = {
  readonly approval: AgentApproval;
  readonly shown?: boolean | undefined;
};

export function ApprovalRow({ approval, shown }: ApprovalRowProps) {
  const { nodeId, kind, title, label, asked, left } = useAskedWords(approval);
  const kept = approval.keptAnswer ? keptAnswerOf(approval).waits : undefined;
  return (
    <SlimRow
      name={title}
      label={label}
      description={`${asked}. ${left}`}
      mark={<ComputerMark id={nodeId ?? ''} moves={false} />}
      state={
        <StateLine
          plain
          inHeader
          label={kept ?? actions[kind]}
          color={kept ? '$textMuted' : '$warningText'}
        />
      }
      text={asked}
      when={left}
      shown={shown}
      onPress={() => openApproval(approval.id)}
    />
  );
}
