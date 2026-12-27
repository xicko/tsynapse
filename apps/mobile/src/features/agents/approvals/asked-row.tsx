import { t } from '@lingui/core/macro';
import type { AgentAsked, AgentAttachment } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';
import { clockTime } from '@/time/format-time';

import { AskedAnswers } from './asked-answers';

type Outcomes = Readonly<Record<AgentAsked['outcome'], string>>;

const outcomes: Readonly<Record<AgentAsked['kind'], Outcomes>> = {
  question: {
    allowed: t`You answered`,
    denied: t`Left to the agent`,
    expired: t`Nobody answered in time`,
    withdrawn: t`Closed without an answer`,
  },
  plan: {
    allowed: t`Plan approved`,
    denied: t`Plan rejected`,
    expired: t`Nobody answered the plan in time`,
    withdrawn: t`Plan closed without an answer`,
  },
};

type AskedRowProps = {
  readonly asked: AgentAsked;
  readonly attachments: readonly AgentAttachment[] | undefined;
  readonly at: string;
  readonly now: number;
};

export function AskedRow({ asked, attachments, at, now }: AskedRowProps) {
  const { kind, outcome, reason, questions = [], answers } = asked;
  const isChange = kind === 'plan' && outcome === 'denied' && Boolean(reason);
  const label = isChange ? t`You asked for a change of the plan` : outcomes[kind][outcome];
  return (
    <YStack pl="$3" gap="$2" borderLeftWidth="$line.strong" borderColor="$borderStrong">
      {questions.length > 0 ? (
        <AskedAnswers questions={questions} answers={answers} attachments={attachments} />
      ) : null}
      {reason ? <PlainText>{reason}</PlainText> : null}
      <Text fontSize="$1" color="$textMuted">
        {`${label} · ${clockTime(at, now)}`}
      </Text>
    </YStack>
  );
}
