import { Info } from '@tamagui/lucide-icons';
import { Section } from '@tsynapse/ui';
import { Button, YGroup } from 'tamagui';
import type { BackgroundServices, ServiceState } from 'tsynapse-native';

import { openScreen } from './open-screen';
import { Hint, StatusRow } from './service-rows';

export type ServiceSectionProps = {
  readonly services: BackgroundServices;
  readonly state: ServiceState;
  readonly onChanged: () => void;
};

function waitingText(count: number): string {
  return count === 1
    ? '1 notification waits for the hub.'
    : `${count} notifications wait for the hub.`;
}

function MirrorSection({ services, state }: ServiceSectionProps) {
  const { mirrorAllowed, waitingNotifications } = state;
  return (
    <Section label="Send notifications of this phone to the hub">
      <YGroup gap="$0.5">
        <StatusRow
          label="Notification access"
          on={mirrorAllowed}
          onPress={() => openScreen(services.openMirrorSettings)}
        >
          {mirrorAllowed ? 'Allowed' : 'Not allowed'}
        </StatusRow>
        {mirrorAllowed ? null : (
          <Button justify="flex-start" icon={Info} onPress={() => openScreen(services.openAppInfo)}>
            App Info
          </Button>
        )}
      </YGroup>
      {mirrorAllowed ? null : (
        <Hint>
          If Android calls this a restricted setting, open App Info, then the menu at the top right,
          and choose Allow restricted settings.
        </Hint>
      )}
      {waitingNotifications > 0 ? <Hint>{waitingText(waitingNotifications)}</Hint> : null}
    </Section>
  );
}

function PushSection({ services, state, onChanged }: ServiceSectionProps) {
  const { notificationsAllowed, pushSetUp } = state;
  const change = () => {
    if (notificationsAllowed) openScreen(services.openNotificationSettings);
    else void services.allowNotifications().then(onChanged, onChanged);
  };
  return (
    <Section label="Show notifications on this phone">
      <StatusRow label="Notifications" on={notificationsAllowed} onPress={change}>
        {notificationsAllowed ? 'Allowed' : 'Not allowed'}
      </StatusRow>
      {pushSetUp ? null : (
        <Hint>
          This build has no Firebase settings, so the hub cannot send messages to this phone.
        </Hint>
      )}
    </Section>
  );
}

function BatterySection({ services, state }: ServiceSectionProps) {
  const { batteryUnrestricted } = state;
  const { openAppInfo, askForUnrestrictedBattery } = services;
  return (
    <Section label="Battery use">
      <StatusRow
        label="Battery use"
        on={batteryUnrestricted}
        onPress={() => openScreen(batteryUnrestricted ? openAppInfo : askForUnrestrictedBattery)}
      >
        {batteryUnrestricted ? 'Not restricted' : 'Restricted'}
      </StatusRow>
      {batteryUnrestricted ? null : (
        <Hint>Android delays notifications and battery updates while the phone sleeps.</Hint>
      )}
    </Section>
  );
}

export function PermissionSections(props: ServiceSectionProps) {
  return (
    <>
      <MirrorSection {...props} />
      <PushSection {...props} />
      <BatterySection {...props} />
    </>
  );
}
