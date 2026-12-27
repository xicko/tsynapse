import { t } from '@lingui/core/macro';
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
        <StatusRow label={t`Send to the hub`} icon="hub" on={mirrorAllowed} onPress={change}>
          {mirrorAllowed ? t`Allowed` : t`Not allowed`}
        </StatusRow>
        {mayBeRestricted ? (
          <Row title={t`App info`} icon="info" onPress={() => openScreen(services.openAppInfo)} />
        ) : null}
      </Group>
      {mayBeRestricted ? (
        <Hint>{t`Greyed out? App info, top right: Allow restricted settings`}</Hint>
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
          label={t`Show them here`}
          icon="notifications"
          on={notificationsAllowed}
          onPress={change}
        >
          {notificationsAllowed ? t`Allowed` : t`Not allowed`}
        </StatusRow>
        {notificationsAllowed && approvalsPassDoNotDisturb !== null ? (
          <StatusRow
            label={t`Requests during Do Not Disturb`}
            icon="quiet"
            on={approvalsPassDoNotDisturb}
            optional
            onPress={() => openScreen(services.openApprovalSettings)}
          >
            {approvalsPassDoNotDisturb ? t`Allowed` : t`Silenced`}
          </StatusRow>
        ) : null}
        {notificationsAllowed && pushSetUp ? (
          <StatusRow
            label={t`Agents at work`}
            icon="agents"
            on={showsAgentsAtWork}
            optional
            onPress={() => openScreen(services.openAtWorkSettings)}
          >
            {showsAgentsAtWork ? t`Shown` : t`Off`}
          </StatusRow>
        ) : null}
        {notificationsAllowed && pushSetUp ? <PushTestRow test={test} last={last} /> : null}
      </Group>
      <PushTestAnswer test={test} />
      {pushSetUp ? null : (
        <Hint>{t`Without Firebase, this app gets no messages from the hub.`}</Hint>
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
        <StatusRow label={t`Battery use`} icon="battery" on={batteryUnrestricted} onPress={change}>
          {batteryUnrestricted ? t`Not restricted` : t`Restricted`}
        </StatusRow>
      </Group>
      {batteryUnrestricted ? null : (
        <Hint>{t`Without this, messages come late while the phone sleeps.`}</Hint>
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
