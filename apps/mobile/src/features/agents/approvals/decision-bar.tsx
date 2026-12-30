import { t } from '@lingui/core/macro';
import { QuietButton, scale, Text, useTypedText } from '@tsynapse/ui';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { Check, Fingerprint, Pencil, X } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { AnswerButton } from '@/components/answer-button';
import { AskPhoneButton } from '@/features/approvers/ask-phone-button';
import { PhoneNote } from '@/features/approvers/phone-note';
import { asksPhone, useNeedsPhone } from '@/features/approvers/use-approvers';

import { openAlways } from '../always/always-sheet';
import { howLongWorkers, whyItAsks } from '../always/always-words';
import { MultilineField } from '../multiline-field';
import { useSignedAllow } from '../dangers/use-signed-allow';
import { useComputers } from '../use-computers';

import { AnswerRow } from './answer-row';
import type { useDecide } from './approval-queries';
import { FailedAnswer } from './failed-answer';
import { reasonLimit } from './request';
import { WiderAnswers } from './wider-answers';

type DecisionBarProps = {
  readonly approval: AgentApproval;
  readonly session: AgentSession;
  readonly decide: ReturnType<typeof useDecide>;
  readonly ready: boolean;
  readonly blocked: string | undefined;
  readonly later: string | undefined;
  readonly suggestedReason: string;
};

function useAlways(approval: AgentApproval, session: AgentSession, isLater: boolean) {
  const { get } = useComputers();
  const { command } = approval;
  if (!command || isLater) return { asks: undefined, always: undefined };
  const asks = whyItAsks(command);
  const mayAlways = !asks && get(session.nodeId)?.trust?.mayAllow;
  const always = mayAlways ? () => openAlways({ approval, command, session }) : undefined;
  return { asks, always };
}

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

export function DecisionBar({
  approval,
  session,
  decide,
  ready,
  blocked,
  later,
  suggestedReason,
}: DecisionBarProps) {
  const [reason, setReason] = useState(suggestedReason);
  useTypedText(reason);
  const [explaining, setExplaining] = useState(suggestedReason !== '');
  const { mutate, isPending, variables, error } = decide;
  const sending = isPending ? variables?.decision : undefined;

  const deny = () => {
    if (!ready) return;
    const trimmed = reason.trim();
    mutate({ decision: 'deny', ...(explaining && trimmed ? { reason: trimmed } : {}) });
  };
  const { asks, always } = useAlways(approval, session, later !== undefined);
  const workers = useWorkersNote(approval);
  const step = useSignedAllow(approval, session.nodeId, decide);
  const needsPhone = useNeedsPhone();
  const approvers = needsPhone ?? step?.elsewhere;
  const wasSent = asksPhone(error);
  const mayAllow = ready && blocked === undefined;
  const allow = () => {
    if (!mayAllow) return;
    if (step) step.allow();
    else mutate({ decision: 'allow' });
  };
  const allowForSession = () => {
    if (mayAllow) mutate({ decision: 'allow', forSession: true });
  };

  return (
    <YStack gap="$2">
      <FailedAnswer error={error ?? step?.error} />
      {step?.refusal ? <Text color="$dangerText">{step.refusal}</Text> : null}
      {explaining ? (
        <MultilineField
          label={t`Reason for a no`}
          hint={t`The agent reads it and can try something else.`}
          value={reason}
          onChangeText={setReason}
          onSubmit={deny}
          autoFocus={suggestedReason === ''}
          maxLength={reasonLimit}
          minH={scale.size[10]}
        />
      ) : null}
      {approvers ? (
        <PhoneNote approvers={approvers} wasSent={wasSent} />
      ) : (blocked ?? later) ? (
        <Text fontSize="$2" color="$color">
          {blocked ?? later}
        </Text>
      ) : null}
      <AnswerRow
        until={approval.expiresAt}
        asksPhone={approvers !== undefined}
        first={
          <AnswerButton
            key={ready ? 'deny' : 'deny later'}
            look="plain"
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
            onSession={approval.repeatable ? allowForSession : undefined}
            onAlways={always}
          />
        )}
      </XStack>
      {approval.repeatable && !approvers ? (
        <Note>{t`Exactly this command, in this folder and session, runs again without a question.`}</Note>
      ) : null}
      {asks ? <Note>{asks}</Note> : null}
      {workers && !approvers ? <Note>{workers}</Note> : null}
    </YStack>
  );
}
