import { Info } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';
import type { BackgroundServices, ServiceState } from 'tsynapse-native';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { openScreen } from './open-screen';
import { OneTimeCodes } from './one-time-codes';
import { PushTestAnswer, PushTestRow, usePushTest } from './push-test';
import { leftOutText, waitingText } from './queue-text';
import { Hint, StatusRow } from './service-rows';

export type ServiceSectionProps = {
  readonly services: BackgroundServices;
  readonly state: ServiceState;
  readonly onChanged: () => void;
};

function MirrorSection({ services, state, onChanged }: ServiceSectionProps) {
  const { mirrorAllowed } = state;
  const now = useNow();
  const waiting = waitingText(state, now);
  const leftOut = leftOutText(state, now);
  return (
    <Section label="Send notifications of this phone to the hub">
      <Group>
        <StatusRow
          label="Notification access"
          on={mirrorAllowed}
          onPress={() => openScreen(services.openMirrorSettings)}
        >
          {mirrorAllowed ? 'Allowed' : 'Not allowed'}
        </StatusRow>
        {mirrorAllowed ? null : (
          <Row title="App Info" icon={Info} onPress={() => openScreen(services.openAppInfo)} />
        )}
      </Group>
      {mirrorAllowed ? null : (
        <Hint>
          If Android calls this a restricted setting, open App Info, then the menu at the top right,
          and choose Allow restricted settings.
        </Hint>
      )}
      {waiting ? <Hint>{waiting}</Hint> : null}
      {leftOut ? <Hint>{leftOut}</Hint> : null}
      {mirrorAllowed && state.oneTimeCodesHidden ? (
        <OneTimeCodes services={services} state={state} onChanged={onChanged} />
      ) : null}
    </Section>
  );
}

function PushSection({ services, state, onChanged }: ServiceSectionProps) {
  const { notificationsAllowed, pushSetUp, lastMessageAt, approvalsPassDoNotDisturb } = state;
  const now = useNow();
  const test = usePushTest();
  const change = () => {
    if (notificationsAllowed) openScreen(services.openNotificationSettings);
    else void services.allowNotifications().then(onChanged, onChanged);
  };
  return (
    <Section label="Show notifications on this phone">
      <Group>
        <StatusRow label="Notifications" on={notificationsAllowed} onPress={change}>
          {notificationsAllowed ? 'Allowed' : 'Not allowed'}
        </StatusRow>
        {notificationsAllowed && approvalsPassDoNotDisturb !== null ? (
          <StatusRow
            label="Approvals during Do Not Disturb"
            on={approvalsPassDoNotDisturb}
            optional
            onPress={() => openScreen(services.openApprovalSettings)}
          >
            {approvalsPassDoNotDisturb ? 'Allowed' : 'Silenced'}
          </StatusRow>
        ) : null}
        {notificationsAllowed && pushSetUp ? <PushTestRow test={test} /> : null}
      </Group>
      <PushTestAnswer test={test} />
      {pushSetUp ? null : (
        <Hint>
          This build has no Firebase settings, so the hub cannot send messages to this phone.
        </Hint>
      )}
      {lastMessageAt ? <Hint>Last message of the hub: {clockTime(lastMessageAt, now)}</Hint> : null}
    </Section>
  );
}

function BatterySection({ services, state }: ServiceSectionProps) {
  const { batteryUnrestricted } = state;
  const { openAppInfo, askForUnrestrictedBattery } = services;
  return (
    <Section label="Battery use">
      <Group>
        <StatusRow
          label="Battery use"
          on={batteryUnrestricted}
          onPress={() => openScreen(batteryUnrestricted ? openAppInfo : askForUnrestrictedBattery)}
        >
          {batteryUnrestricted ? 'Not restricted' : 'Restricted'}
        </StatusRow>
      </Group>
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
