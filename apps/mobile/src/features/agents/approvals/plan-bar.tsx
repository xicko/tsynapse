import { t } from '@lingui/core/macro';
import type { AgentApproval } from '@tsynapse/api';
import { ArrowUp, Check } from '@tamagui/lucide-icons';
import { scale, Text, useTypedText } from '@tsynapse/ui';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { AnswerButton } from '@/components/answer-button';
import { AskPhoneButton } from '@/features/approvers/ask-phone-button';
import { PhoneNote } from '@/features/approvers/phone-note';
import { asksPhone, useNeedsPhone } from '@/features/approvers/use-approvers';

import { MultilineField } from '../multiline-field';

import { AnswerRow } from './answer-row';
import type { useDecide } from './approval-queries';
import { FailedAnswer } from './failed-answer';
import { reasonLimit } from './request';

type PlanBarProps = {
  readonly approval: AgentApproval;
  readonly decide: ReturnType<typeof useDecide>;
  readonly ready: boolean;
  readonly blocked: string | undefined;
  readonly afterwards: string;
  readonly actsAlone: boolean;
  readonly suggestedChange: string;
};

export function PlanBar({
  approval,
  decide,
  ready,
  blocked,
  afterwards,
  actsAlone,
  suggestedChange,
}: PlanBarProps) {
  const [change, setChange] = useState(suggestedChange);
  const [changing, setChanging] = useState(suggestedChange !== '');
  useTypedText(change);
  const { mutate, isPending, variables, error } = decide;
  const sending = isPending ? variables : undefined;
  const reason = change.trim();

  const sendChange = () => {
    if (ready && reason) mutate({ decision: 'deny', reason });
  };
  const reject = () => {
    if (ready) mutate({ decision: 'deny' });
  };
  const mayNot = useNeedsPhone();
  const approvers = actsAlone ? mayNot : undefined;
  const wasSent = asksPhone(error);
  const mayApprove = ready && blocked === undefined;
  const approve = () => {
    if (mayApprove) mutate({ decision: 'allow' });
  };

  return (
    <YStack gap="$2">
      <FailedAnswer error={error} />
      {changing ? (
        <MultilineField
          label={t`What should change?`}
          hint={t`The agent reads it and plans again.`}
          value={change}
          onChangeText={setChange}
          onSubmit={sendChange}
          autoFocus={suggestedChange === ''}
          maxLength={reasonLimit}
          minH={scale.size[10]}
        />
      ) : approvers ? (
        <PhoneNote approvers={approvers} wasSent={wasSent} />
      ) : (
        <Text fontSize="$2" color="$color">
          {blocked ?? afterwards}
        </Text>
      )}
      <AnswerRow
        until={approval.expiresAt}
        asksPhone={approvers !== undefined && !changing}
        first={
          <AnswerButton look="plain" disabled={isPending} onPress={() => setChanging(!changing)}>
            {changing ? t`Back` : t`Change it…`}
          </AnswerButton>
        }
        second={
          changing ? (
            <AnswerButton
              key="send"
              look="primary"
              icon={ArrowUp}
              disabled={isPending || !reason}
              busy={sending?.reason !== undefined}
              onPress={sendChange}
            >
              {t`Send`}
            </AnswerButton>
          ) : approvers ? (
            <AskPhoneButton
              wasSent={wasSent}
              busy={sending?.decision === 'allow'}
              disabled={isPending}
              onPress={() => mutate({ decision: 'allow' })}
            />
          ) : (
            <AnswerButton
              key={mayApprove ? 'approve' : 'approve later'}
              look="primary"
              icon={Check}
              disabled={isPending || !mayApprove}
              busy={sending?.decision === 'allow'}
              onPress={approve}
            >
              {t`Approve`}
            </AnswerButton>
          )
        }
      />
      <XStack>
        <AnswerButton
          look="plain"
          disabled={isPending}
          busy={sending?.decision === 'deny' && sending.reason === undefined}
          onPress={reject}
        >
          {t`Reject it and stop`}
        </AnswerButton>
      </XStack>
    </YStack>
  );
}
