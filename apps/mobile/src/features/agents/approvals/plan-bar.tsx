import type { AgentApproval } from '@tsynapse/api';
import { ArrowUp, Check } from '@tamagui/lucide-icons';
import { Button, oneOff, scale, useTypedText } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { MultilineField } from '../multiline-field';

import type { useDecide } from './approval-queries';
import { FailedAnswer } from './failed-answer';
import { reasonLimit } from './request';
import { TimeLeft } from './time-left';

const buttonWidth = oneOff(112, 'three fit beside each other on a phone');

type PlanBarProps = {
  readonly approval: AgentApproval;
  readonly decide: ReturnType<typeof useDecide>;
  readonly ready: boolean;
  readonly blocked: string | undefined;
  readonly afterwards: string;
  readonly suggestedChange: string;
};

export function PlanBar({
  approval,
  decide,
  ready,
  blocked,
  afterwards,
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
  const approve = () => {
    if (ready && blocked === undefined) mutate({ decision: 'allow' });
  };

  return (
    <YStack gap="$2">
      <FailedAnswer error={error} />
      {changing ? (
        <MultilineField
          label="What should change?"
          hint="The agent reads it and plans again."
          value={change}
          onChangeText={setChange}
          onSubmit={sendChange}
          autoFocus={suggestedChange === ''}
          maxLength={reasonLimit}
          minH={scale.size[10]}
        />
      ) : (
        <Text fontSize="$2" color="$color">
          {blocked ?? afterwards}
        </Text>
      )}
      <XStack items="center" justify="space-between" gap="$3">
        <Button
          width={buttonWidth}
          px="$2"
          disabled={isPending}
          onPress={() => setChanging(!changing)}
        >
          {changing ? 'Back' : 'Change it…'}
        </Button>
        <TimeLeft until={approval.expiresAt} flex={1} text="center" />
        {changing ? (
          <Button
            key="send"
            look="primary"
            width={buttonWidth}
            icon={ArrowUp}
            disabled={isPending || !reason}
            busy={sending?.reason !== undefined}
            onPress={sendChange}
          >
            Send
          </Button>
        ) : (
          <Button
            key={blocked === undefined ? 'approve' : 'approve later'}
            look="primary"
            width={buttonWidth}
            px="$2"
            icon={Check}
            disabled={isPending || blocked !== undefined}
            busy={sending?.decision === 'allow'}
            onPress={approve}
          >
            Approve
          </Button>
        )}
      </XStack>
      <XStack>
        <Button
          look="outline"
          disabled={isPending}
          busy={sending?.decision === 'deny' && sending.reason === undefined}
          onPress={reject}
        >
          Reject it and stop
        </Button>
      </XStack>
    </YStack>
  );
}
