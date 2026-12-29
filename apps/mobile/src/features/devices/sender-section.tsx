import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { YStack } from 'tamagui';

import { senderFacts } from '@/features/notifications/sender-text';
import { useNotificationSenders } from '@/features/notifications/senders-queries';
import { CodesCommand } from '@/features/services/codes-command';
import { Hint } from '@/features/services/service-rows';
import { androidPackage } from '@/releases/android-package';

import { FactRow, FactSection } from './fact-section';

function HiddenCodesHelp() {
  return (
    <YStack gap="$2">
      <Hint>{t`Open Notifications in tsynapse on that phone.`}</Hint>
      <CodesCommand packageName={androidPackage} />
    </YStack>
  );
}

type SenderSectionProps = {
  readonly device: Device;
  readonly now: number;
};

export function SenderSection({ device, now }: SenderSectionProps) {
  const sender = useNotificationSenders().find(({ deviceId }) => deviceId === device.id);
  if (!sender) return null;
  const { state, waiting, leftOut } = senderFacts(sender, device.online, now);
  return (
    <YStack gap="$2">
      <FactSection title={t`Notifications`}>
        <FactRow label={t`State`} icon="state" value={state} />
        {waiting ? <FactRow label={t`Waiting`} icon="waiting" value={waiting} /> : null}
        {leftOut ? <FactRow label={t`Left out`} icon="leftOut" value={leftOut} /> : null}
        {sender.codesHidden ? (
          <FactRow label={t`One-time codes`} icon="codes" value={t`Hidden by Android`} />
        ) : null}
      </FactSection>
      {sender.codesHidden && !device.current ? <HiddenCodesHelp /> : null}
    </YStack>
  );
}
