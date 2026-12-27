import { t } from '@lingui/core/macro';
import { Button, scale, Text, useTypedText } from '@tsynapse/ui';
import type { AgentApproval, AgentSession } from '@tsynapse/api';
import { Check, X } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import { openAlways } from '../always/always-sheet';
import { whyItAsks } from '../always/always-words';
import { MultilineField } from '../multiline-field';
import { useComputers } from '../use-computers';

import { AnswerRow } from './answer-row';
import type { useDecide } from './approval-queries';
import { FailedAnswer } from './failed-answer';
import { reasonLimit } from './request';

type DecisionBarProps = {
  readonly approval: AgentApproval;
  readonly session: AgentSession;
  readonly decide: ReturnType<typeof useDecide>;
  readonly ready: boolean;
  readonly blocked: string | undefined;
  readonly later: string | undefined;
  readonly suggestedReason: string;
};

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
  const { get } = useComputers();
  const command = later === undefined ? approval.command : undefined;
  const asks = command && whyItAsks(command);
  const always =
    command && !asks && get(session.nodeId)?.trust?.mayAllow
      ? () => openAlways({ approval, command, session })
      : undefined;
  const mayAllow = ready && blocked === undefined;
  const allow = () => {
    if (mayAllow) mutate({ decision: 'allow' });
  };
  const allowForSession = () => {
    if (mayAllow) mutate({ decision: 'allow', forSession: true });
  };

  return (
    <YStack gap="$2">
      <FailedAnswer error={error} />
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
      {(blocked ?? later) ? (
        <Text fontSize="$2" color="$color">
          {blocked ?? later}
        </Text>
      ) : null}
      <AnswerRow
        until={approval.expiresAt}
        first={
          <Button
            key={ready ? 'deny' : 'deny later'}
            px="$2"
            icon={X}
            disabled={isPending || !ready}
            busy={sending === 'deny'}
            onPress={deny}
          >
            {t`Deny`}
          </Button>
        }
        second={
          <Button
            key={blocked === undefined ? 'allow' : 'allow later'}
            look="primary"
            px="$2"
            icon={Check}
            disabled={isPending || blocked !== undefined}
            busy={sending === 'allow'}
            onPress={allow}
          >
            {t`Allow`}
          </Button>
        }
      />
      <XStack flexWrap="wrap" items="center" justify="space-between" gap="$2">
        {explaining ? null : (
          <Button look="outline" onPress={() => setExplaining(true)}>
            {t`Deny with a reason…`}
          </Button>
        )}
        <XStack shrink={1} flexWrap="wrap" justify="flex-end" gap="$2" ml="auto">
          {approval.repeatable ? (
            <Button
              key={mayAllow ? 'allow for session' : 'allow for session later'}
              look="outline"
              disabled={isPending || !mayAllow}
              onPress={allowForSession}
            >
              {t`Allow for this session`}
            </Button>
          ) : null}
          {always ? (
            <Button
              key={mayAllow ? 'always' : 'always later'}
              look="outline"
              disabled={isPending || !mayAllow}
              onPress={always}
            >
              {t`Always…`}
            </Button>
          ) : null}
        </XStack>
      </XStack>
      {approval.repeatable ? (
        <Text fontSize="$2" color="$textMuted">
          {t`Exactly this command, in this folder and session, runs again without a question.`}
        </Text>
      ) : null}
      {asks ? (
        <Text fontSize="$2" color="$textMuted">
          {asks}
        </Text>
      ) : null}
    </YStack>
  );
}
