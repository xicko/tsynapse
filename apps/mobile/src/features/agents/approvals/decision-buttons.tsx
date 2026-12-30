import { t } from '@lingui/core/macro';
import { Check, Fingerprint, X } from '@tamagui/lucide-icons';
import { Text } from '@tsynapse/ui';

import { AnswerButton } from '@/components/answer-button';
import { AskPhoneButton } from '@/features/approvers/ask-phone-button';
import { PhoneNote } from '@/features/approvers/phone-note';

import type { RequestDecision } from './use-decision';

type DecisionProps = { readonly decision: RequestDecision; readonly short?: boolean };
type DenyProps = DecisionProps & { readonly reason?: string };

export function DenyButton({ decision, reason, short = false }: DenyProps) {
  const { ready, isPending, sending, deny } = decision;
  return (
    <AnswerButton
      key={ready ? 'deny' : 'deny later'}
      look="plain"
      {...(short ? { mx: 0 } : { icon: X })}
      disabled={isPending || !ready}
      busy={sending === 'deny'}
      onPress={() => deny(reason)}
    >
      {t`Deny`}
    </AnswerButton>
  );
}

export function AllowButton({ decision, short = false }: DecisionProps) {
  const { approvers, wasSent, sending, isPending, mayAllow, step, askPhone, allow, refused } =
    decision;
  if (approvers) {
    return (
      <AskPhoneButton
        short={short}
        wasSent={wasSent}
        busy={sending === 'allow'}
        disabled={isPending}
        onPress={askPhone}
      />
    );
  }
  if (refused) return null;
  return (
    <AnswerButton
      key={mayAllow ? 'allow' : 'allow later'}
      look="primary"
      {...(short && !step ? {} : { icon: step ? Fingerprint : Check })}
      disabled={isPending || step?.isPending || !mayAllow}
      busy={sending === 'allow' || step?.isPending === true}
      onPress={allow}
    >
      {t`Allow`}
    </AnswerButton>
  );
}

export function Refusal({ decision }: Pick<DecisionProps, 'decision'>) {
  const refusal = decision.step?.refusal;
  return refusal ? <Text color="$dangerText">{refusal}</Text> : null;
}

type HoldsProps = Pick<DecisionProps, 'decision'> & { readonly tellsToRead?: boolean };

export function WhatHoldsItUp({ decision, tellsToRead = true }: HoldsProps) {
  const { approvers, wasSent, refused, blocked, isUnread, later } = decision;
  if (approvers) return <PhoneNote approvers={approvers} wasSent={wasSent} />;
  const unread = isUnread && tellsToRead ? t`Read the request to its end to allow it.` : undefined;
  const reason = refused ?? blocked ?? unread ?? later;
  return reason ? (
    <Text fontSize="$2" color="$color">
      {reason}
    </Text>
  ) : null;
}
