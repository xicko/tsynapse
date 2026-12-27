import { t } from '@lingui/core/macro';

import type { useKnownAccounts } from '@/features/agents/accounts/account-queries';
import type { useDevices } from '@/features/devices/devices-queries';
import { useTellMissing } from '@/queries/missing-parts';
import { useLastingError } from '@/queries/use-lasting-error';

import { DevicesPart } from './devices-part';
import { LimitsPart } from './limits-part';
import { QuietLine } from './quiet-line';

type LimitsAndDevicesProps = {
  readonly limits: ReturnType<typeof useKnownAccounts>;
  readonly devices: ReturnType<typeof useDevices>;
  readonly now: number;
  readonly showDevices: () => void;
};

export function LimitsAndDevices({ limits, devices, now, showDevices }: LimitsAndDevicesProps) {
  const { accounts, isAsking } = limits;
  const limitsError = useLastingError(accounts);
  const devicesError = useLastingError(devices);
  useTellMissing(accounts, t`limits`);
  useTellMissing(devices, t`devices`);
  if (!accounts.data && !limitsError)
    return <QuietLine>{t`Loading limits and devices…`}</QuietLine>;
  return (
    <>
      {accounts.data ? (
        <LimitsPart accounts={accounts.data.items} isAsking={isAsking} now={now} />
      ) : null}
      {devices.data ? (
        <DevicesPart devices={devices.data} now={now} showAll={showDevices} />
      ) : devicesError ? null : (
        <QuietLine>{t`Loading devices…`}</QuietLine>
      )}
    </>
  );
}
