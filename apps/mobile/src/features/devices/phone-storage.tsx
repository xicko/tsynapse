import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { timeAgo } from '@/time/format-time';

import { isOld, roomOn } from './disk-facts';
import { FactRow, FactSection } from './fact-section';

type PhoneStorageProps = { readonly device: Device; readonly now: number };

export function PhoneStorage({ device: { phoneState }, now }: PhoneStorageProps) {
  if (!phoneState) return null;
  const { measuredAt } = phoneState;
  return (
    <FactSection title={t`Free space`}>
      <FactRow label={t`Free`} icon="disk" value={roomOn(phoneState)} />
      {isOld({ disksAt: measuredAt }, now) ? (
        <FactRow label={t`Measured`} icon="measured" value={timeAgo(measuredAt, now)} />
      ) : null}
    </FactSection>
  );
}
