import { t } from '@lingui/core/macro';
import { QuietButton, scale, Text, useTypedText } from '@tsynapse/ui';
import type { AgentApproval } from '@tsynapse/api';
import { Pencil } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { howLongWorkers } from '../always/always-words';
import { MultilineField } from '../multiline-field';
import { useComputers } from '../use-computers';

import { AnswerRow } from './answer-row';
import { AllowButton, DenyButton, Refusal, WhatHoldsItUp } from './decision-buttons';
import { FailedAnswer } from './failed-answer';
import { reasonLimit } from './request';
import type { RequestDecision } from './use-decision';
import { WiderAnswers } from './wider-answers';

type DecisionBarProps = {
  readonly approval: AgentApproval;
  readonly decision: RequestDecision;
  readonly suggestedReason: string;
};

function useWorkersNote({ worker }: AgentApproval) {
  const { nameOf } = useComputers();
  return worker && howLongWorkers(worker.project, nameOf(worker.nodeId));
}

function Note({ children }: { readonly children: string }) {
  return (
    <Text fontSize="$2" color="$textMuted">
      {children}
    </Text>
  );
}

export function DecisionBar({ approval, decision, suggestedReason }: DecisionBarProps) {
  const [reason, setReason] = useState(suggestedReason);
  useTypedText(reason);
  const [explaining, setExplaining] = useState(suggestedReason !== '');
  const { approvers, asks, always, mayAllow, isPending, refused } = decision;
  const workers = useWorkersNote(approval);
  const given = explaining ? reason.trim() : '';

  return (
    <YStack gap="$2">
      <FailedAnswer error={decision.error} />
      <Refusal decision={decision} />
      {explaining ? (
        <MultilineField
          label={t`Reason for a no`}
          hint={t`The agent reads it and can try something else.`}
          value={reason}
          onChangeText={setReason}
          onSubmit={() => decision.deny(given)}
          autoFocus={suggestedReason === ''}
          maxLength={reasonLimit}
          minH={scale.size[10]}
        />
      ) : null}
      <WhatHoldsItUp decision={decision} />
      <AnswerRow
        until={approval.expiresAt}
        asksPhone={approvers !== undefined}
        first={
          <AnswerButton
            key={ready ? 'deny' : 'deny later'}
            look="outline"
            icon={X}
            disabled={isPending || !ready}
            busy={sending === 'deny'}
            onPress={deny}
          >
            {t`Deny`}
          </AnswerButton>
        }
        second={
          approvers ? (
            <AskPhoneButton
              wasSent={wasSent}
              busy={sending === 'allow'}
              disabled={isPending}
              onPress={() => mutate({ decision: 'allow' })}
            />
          ) : (
            <AnswerButton
              key={mayAllow ? 'allow' : 'allow later'}
              look="primary"
              icon={step ? Fingerprint : Check}
              disabled={isPending || step?.isPending || !mayAllow}
              busy={sending === 'allow' || step?.isPending === true}
              onPress={allow}
            >
              {t`Allow`}
            </AnswerButton>
          )
        }
      />
      <XStack flexWrap="wrap" items="center" justify="space-between" gap="$2">
        {explaining ? null : (
          <QuietButton mx="$-2" icon={Pencil} onPress={() => setExplaining(true)}>
            {t`Deny with a reason…`}
          </QuietButton>
        )}
        {approvers ? null : (
          <WiderAnswers
            mayAllow={mayAllow}
            isPending={isPending}
            onSession={approval.repeatable ? decision.allowForSession : undefined}
            onAlways={always}
          />
        )}
      </XStack>
      {approval.repeatable && !approvers ? (
        <Note>{t`Exactly this command, in this folder and session, runs again without a question.`}</Note>
      ) : null}
      {asks ? <Note>{asks}</Note> : null}
      {workers && !approvers && !refused ? <Note>{workers}</Note> : null}
    </YStack>
  );
}
