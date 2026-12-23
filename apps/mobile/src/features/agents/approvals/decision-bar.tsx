import { Button, useTypedText } from '@tsynapse/ui';
import type { AgentApproval } from '@tsynapse/api';
import { Check, X } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Text, XStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { BottomBar } from '../bottom-bar';
import { MultilineField } from '../multiline-field';
import { Notice } from '../notice';

import { wasAnsweredBefore, type useDecide } from './approval-queries';
import { TimeLeft } from './time-left';

const buttonWidth = 116;
const reasonLimit = 1_000;

type DecisionBarProps = {
  readonly approval: AgentApproval;
  readonly decide: ReturnType<typeof useDecide>;
  readonly ready: boolean;
  readonly blocked: string | undefined;
  readonly suggestedReason: string;
};

function FailedAnswer({ error }: { readonly error: unknown }) {
  return (
    <Notice
      tone="error"
      title={
        wasAnsweredBefore(error) ? 'Your answer did not count' : 'Your answer was not confirmed'
      }
      message={failureMessage(error)}
    />
  );
}

export function DecisionBar({
  approval,
  decide,
  ready,
  blocked,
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
  const mayAllow = ready && blocked === undefined;
  const allow = () => {
    if (mayAllow) mutate({ decision: 'allow' });
  };
  const allowForSession = () => {
    if (mayAllow) mutate({ decision: 'allow', forSession: true });
  };

  return (
    <BottomBar>
      {error ? <FailedAnswer error={error} /> : null}
      {explaining ? (
        <MultilineField
          label="Reason for a no"
          hint="The agent reads it and can try something else."
          value={reason}
          onChangeText={setReason}
          onSubmit={deny}
          autoFocus={suggestedReason === ''}
          maxLength={reasonLimit}
          rows={2}
        />
      ) : null}
      {blocked ? (
        <Text fontSize="$2" color="$color">
          {blocked}
        </Text>
      ) : null}
      <XStack items="center" justify="space-between" gap="$3">
        <Button
          key={ready ? 'deny' : 'deny later'}
          width={buttonWidth}
          icon={X}
          disabled={isPending || !ready}
          busy={sending === 'deny'}
          onPress={deny}
        >
          Deny
        </Button>
        <TimeLeft until={approval.expiresAt} flex={1} text="center" />
        <Button
          key={blocked === undefined ? 'allow' : 'allow later'}
          look="primary"
          width={buttonWidth}
          icon={Check}
          disabled={isPending || blocked !== undefined}
          busy={sending === 'allow'}
          opacity={blocked === undefined ? 1 : 0.4}
          onPress={allow}
        >
          Allow
        </Button>
      </XStack>
      <XStack flexWrap="wrap" items="center" justify="space-between" mx="$-3">
        {explaining ? null : (
          <Button look="ghost" onPress={() => setExplaining(true)}>
            Deny with a reason…
          </Button>
        )}
        {approval.repeatable ? (
          <Button
            key={mayAllow ? 'allow for session' : 'allow for session later'}
            look="ghost"
            disabled={isPending || !mayAllow}
            opacity={mayAllow ? 1 : 0.4}
            onPress={allowForSession}
          >
            Allow for this session
          </Button>
        ) : null}
      </XStack>
      {approval.repeatable ? (
        <Text fontSize="$2" color="$textMuted">
          For this session, exactly this command in this folder runs again without a question, until
          the agent ends.
        </Text>
      ) : null}
    </BottomBar>
  );
}
