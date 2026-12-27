import type { AgentAccount } from '@tsynapse/api';

import { Text } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';

import { LimitBars } from './limit-bars';
import { ageShown, titleOf } from './limit-words';

type AccountLimitsProps = {
  readonly account: Pick<AgentAccount, 'provider' | 'plan' | 'limits' | 'measuredAt'>;
  readonly whose?: string | undefined;
  readonly now: number;
};

export function AccountLimits({ account, whose, now }: AccountLimitsProps) {
  const age = ageShown(account.measuredAt, now);
  return (
    <>
      <Text fontSize="$2" color={age.isOld ? '$warningText' : '$textMuted'}>
        {[titleOf(account), whose && revealHidden(whose), age.text].filter(Boolean).join(' · ')}
      </Text>
      <LimitBars account={account} now={now} />
    </>
  );
}
