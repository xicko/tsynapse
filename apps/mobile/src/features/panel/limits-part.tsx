import { t } from '@lingui/core/macro';
import type { AgentAccount } from '@tsynapse/api';
import { Card, Section } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { AccountLimits } from '@/features/agents/accounts/account-limits';
import { titleOf } from '@/features/agents/accounts/limit-words';

import { QuietLine } from './quiet-line';

type LimitsPartProps = {
  readonly accounts: readonly AgentAccount[];
  readonly isAsking: boolean;
  readonly now: number;
};

export function LimitsPart({ accounts, isAsking, now }: LimitsPartProps) {
  const hasTwin = (account: AgentAccount) =>
    accounts.some((other) => other !== account && titleOf(other) === titleOf(account));
  return (
    <Section label={t`Limits`}>
      {accounts.length > 0 ? (
        <YStack gap="$2">
          {accounts.map((account) => (
            <Card key={account.id} gap="$3">
              <AccountLimits
                account={account}
                whose={hasTwin(account) ? account.name : undefined}
                now={now}
              />
            </Card>
          ))}
        </YStack>
      ) : (
        <QuietLine>
          {isAsking ? t`Asking your computers…` : t`No account with limits is known.`}
        </QuietLine>
      )}
    </Section>
  );
}
