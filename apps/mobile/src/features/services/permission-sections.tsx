import { Group, Row } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';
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
  const [hasTried, setHasTried] = useState(false);
  const mayBeRestricted = hasTried && !mirrorAllowed && !rootIsOn(root);
  const change = () => {
    setHasTried(true);
    if (mirrorAllowed) openScreen(services.openMirrorSettings);
    else runRepair(allowAccess, { services, root, onChanged });
  };
  const now = useNow();
  const waiting = waitingText(state, now);
  const leftOut = leftOutText(state, now);
  return (
    <YStack gap="$2">
      <Group>
        <StatusRow label="Send to the hub" icon="hub" on={mirrorAllowed} onPress={change}>
          {mirrorAllowed ? 'Allowed' : 'Not allowed'}
        </StatusRow>
        {mayBeRestricted ? (
          <Row title="App info" icon="info" onPress={() => openScreen(services.openAppInfo)} />
        ) : null}
      </Group>
      {mayBeRestricted ? (
        <Hint>
          Restricted setting? Open App info, the menu at the top right, and Allow restricted
          settings.
        </Hint>
      ) : null}
      {waiting ? <Hint>{waiting}</Hint> : null}
      {leftOut ? <Hint>{leftOut}</Hint> : null}
      {mirrorAllowed ? <AnswersSwitch {...props} /> : null}
      {mirrorAllowed ? <OneTimeCodes state={state} /> : null}
    </YStack>
  );
}

function PushSection({ services, state, onChanged }: ServiceSectionProps) {
  const { notificationsAllowed, pushSetUp, lastMessageAt, approvalsPassDoNotDisturb } = state;
  const { showsAgentsAtWork } = state;
  const now = useNow();
  const test = usePushTest();
  const last = lastMessageAt ? clockTime(lastMessageAt, now) : undefined;
  const change = () => {
    if (notificationsAllowed) openScreen(services.openNotificationSettings);
    else runRepair(allowMessages, { services, root: state.root, onChanged });
  };
  return (
    <YStack gap="$2">
      <Group>
        <StatusRow
          label="Show them here"
          icon="notifications"
          on={notificationsAllowed}
          onPress={change}
        >
          {notificationsAllowed ? 'Allowed' : 'Not allowed'}
        </StatusRow>
        {notificationsAllowed && approvalsPassDoNotDisturb !== null ? (
          <StatusRow
            label="Approvals always"
            icon="quiet"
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
            icon="agents"
            on={showsAgentsAtWork}
            optional
            onPress={() => openScreen(services.openAtWorkSettings)}
          >
            {showsAgentsAtWork ? 'Shown' : 'Off'}
          </StatusRow>
        ) : null}
        {notificationsAllowed && pushSetUp ? <PushTestRow test={test} last={last} /> : null}
      </Group>
      <PushTestAnswer test={test} />
      {pushSetUp ? null : (
        <Hint>
          This build has no Firebase settings, so the hub cannot send messages to this phone.
        </Hint>
      )}
    </YStack>
  );
}

function BatterySection({ services, state, onChanged }: ServiceSectionProps) {
  const { batteryUnrestricted, root } = state;
  const change = () => {
    if (batteryUnrestricted) openScreen(services.openAppInfo);
    else runRepair(allowBattery, { services, root, onChanged });
  };
  return (
    <YStack gap="$2">
      <Group>
        <StatusRow label="Battery use" icon="battery" on={batteryUnrestricted} onPress={change}>
          {batteryUnrestricted ? 'Not restricted' : 'Restricted'}
        </StatusRow>
      </Group>
      {batteryUnrestricted ? null : (
        <Hint>Without this, messages come late while the phone sleeps.</Hint>
      )}
    </YStack>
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
