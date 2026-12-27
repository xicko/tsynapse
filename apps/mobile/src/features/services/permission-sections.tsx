import { Info } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';
import type { BackgroundServices, ServiceState } from 'tsynapse-native';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { AnswersSwitch } from './answers-switch';
import { openScreen } from './open-screen';
import { OneTimeCodes } from './one-time-codes';
import { PushTestAnswer, PushTestRow, usePushTest } from './push-test';
import { leftOutText, waitingText } from './queue-text';
import { allowAccess, allowBattery, allowMessages, runRepair } from './repairs';
import { rootIsOn } from './root/use-root';
import { Hint, StatusRow } from './service-rows';

export type ServiceSectionProps = {
  readonly services: BackgroundServices;
  readonly state: ServiceState;
  readonly onChanged: () => void;
};

function MirrorSection(props: ServiceSectionProps) {
  const { services, state, onChanged } = props;
  const { mirrorAllowed, root } = state;
  const needsHelp = !mirrorAllowed && !rootIsOn(root);
  const change = () => {
    if (mirrorAllowed) openScreen(services.openMirrorSettings);
    else runRepair(allowAccess, { services, root, onChanged });
  };
  const now = useNow();
  const waiting = waitingText(state, now);
  const leftOut = leftOutText(state, now);
  return (
    <Section label="Send notifications of this phone to the hub">
      <Group>
        <StatusRow label="Notification access" on={mirrorAllowed} onPress={change}>
          {mirrorAllowed ? 'Allowed' : 'Not allowed'}
        </StatusRow>
        {needsHelp ? (
          <Row title="App Info" icon={Info} onPress={() => openScreen(services.openAppInfo)} />
        ) : null}
      </Group>
      {needsHelp ? (
        <Hint>
          If Android calls this a restricted setting, open App Info, then the menu at the top right,
          and choose Allow restricted settings.
        </Hint>
      ) : null}
      {waiting ? <Hint>{waiting}</Hint> : null}
      {leftOut ? <Hint>{leftOut}</Hint> : null}
      {mirrorAllowed ? <AnswersSwitch {...props} /> : null}
      {mirrorAllowed ? <OneTimeCodes state={state} /> : null}
    </Section>
  );
}

function PushSection({ services, state, onChanged }: ServiceSectionProps) {
  const { notificationsAllowed, pushSetUp, lastMessageAt, approvalsPassDoNotDisturb } = state;
  const { showsAgentsAtWork } = state;
  const now = useNow();
  const test = usePushTest();
  const change = () => {
    if (notificationsAllowed) openScreen(services.openNotificationSettings);
    else runRepair(allowMessages, { services, root: state.root, onChanged });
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
        {notificationsAllowed && pushSetUp ? (
          <StatusRow
            label="Agents at work"
            on={showsAgentsAtWork}
            optional
            onPress={() => openScreen(services.openAtWorkSettings)}
          >
            {showsAgentsAtWork ? 'Shown' : 'Off'}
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

function BatterySection({ services, state, onChanged }: ServiceSectionProps) {
  const { batteryUnrestricted, root } = state;
  const change = () => {
    if (batteryUnrestricted) openScreen(services.openAppInfo);
    else runRepair(allowBattery, { services, root, onChanged });
  };
  return (
    <Section label="Battery use">
      <Group>
        <StatusRow label="Battery use" on={batteryUnrestricted} onPress={change}>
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
