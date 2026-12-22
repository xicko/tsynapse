import type { AgentApproval } from '@tsynapse/api';
import { Check, X } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Button, Spinner, Text, XStack } from 'tamagui';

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
  const [explaining, setExplaining] = useState(suggestedReason !== '');
  const { mutate, isPending, variables, error } = decide;
  const sending = isPending ? variables.decision : undefined;

  const deny = () => {
    if (!ready) return;
    const trimmed = reason.trim();
    mutate({ decision: 'deny', ...(explaining && trimmed ? { reason: trimmed } : {}) });
  };
  const allow = () => {
    if (ready && blocked === undefined) mutate({ decision: 'allow' });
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
        <Text fontSize="$2" color="$color11">
          {blocked}
        </Text>
      ) : null}
      <XStack items="center" justify="space-between" gap="$3">
        <Button
          key={ready ? 'deny' : 'deny later'}
          width={buttonWidth}
          icon={sending === 'deny' ? <Spinner color="$color" /> : X}
          disabled={isPending || !ready}
          aria-disabled={isPending || !ready}
          aria-busy={sending === 'deny'}
          onPress={deny}
        >
          Deny
        </Button>
        <TimeLeft until={approval.expiresAt} flex={1} text="center" />
        <Button
          key={blocked === undefined ? 'allow' : 'allow later'}
          themeInverse
          width={buttonWidth}
          icon={sending === 'allow' ? <Spinner color="$color" /> : Check}
          disabled={isPending || blocked !== undefined}
          aria-disabled={isPending || blocked !== undefined}
          aria-busy={sending === 'allow'}
          opacity={blocked === undefined ? 1 : 0.4}
          onPress={allow}
        >
          Allow
        </Button>
      </XStack>
      {explaining ? null : (
        <Button chromeless self="flex-start" ml="$-3" onPress={() => setExplaining(true)}>
          Deny with a reason…
        </Button>
      )}
    </BottomBar>
  );
}
