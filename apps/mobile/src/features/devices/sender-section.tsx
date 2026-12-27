import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { senderFacts } from '@/features/notifications/sender-text';
import { useNotificationSenders } from '@/features/notifications/senders-queries';

import { FactRow, FactSection } from './fact-section';

type SenderSectionProps = {
  readonly device: Device;
  readonly now: number;
};

export function SenderSection({ device, now }: SenderSectionProps) {
  const sender = useNotificationSenders().find(({ deviceId }) => deviceId === device.id);
  if (!sender) return null;
  const { state, waiting, leftOut } = senderFacts(sender, device.online, now);
  return (
    <FactSection title={t`Notifications`}>
      <FactRow label={t`State`} icon="state" value={state} />
      {waiting ? <FactRow label={t`Waiting`} icon="waiting" value={waiting} /> : null}
      {leftOut ? <FactRow label={t`Left out`} icon="leftOut" value={leftOut} /> : null}
    </FactSection>
  );
}
