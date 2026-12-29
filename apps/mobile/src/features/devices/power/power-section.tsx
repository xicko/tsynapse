import { t } from '@lingui/core/macro';
import type { Device, Node } from '@tsynapse/api';
import { useIsMutating } from '@tanstack/react-query';
import { Button, Group, Reveal, Row, showMenu, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { useDevices } from '../devices-queries';
import { deviceKeys } from '../keys';
import { useWake } from '../use-wake';
import { whoWakes } from '../wake-help';
import { powerMenu } from './power-menu';
import { noticeOf, offersPower, powerRowOf, wakeRowOf, type Notice } from './power-view';
import { anywayNames } from './power-words';
import { useChangePower } from './use-power';

type PowerSectionProps = {
  readonly device: Device;
  readonly node: Node | undefined;
};

type NoticeAreaProps = {
  readonly notice: Notice | undefined;
  readonly busy: boolean;
  readonly insist: (action: NonNullable<Notice['anyway']>) => void;
};

function NoticeArea({ notice, busy, insist }: NoticeAreaProps) {
  const anyway = notice?.anyway;
  return (
    <Reveal open={notice !== undefined} inGap="$2">
      <YStack gap="$2" items="flex-start">
        <Text role="status" fontSize="$2" color="$textMuted">
          {notice?.text}
        </Text>
        {anyway ? (
          <Button minH="$true" busy={busy} onPress={() => insist(anyway)}>
            {anywayNames[anyway]}
          </Button>
        ) : null}
      </YStack>
    </Reveal>
  );
}

function wakeNotice({ result, error }: ReturnType<typeof useWake>): Notice | undefined {
  if (error) return { text: failureMessage(error) };
  return result && { text: result.text };
}

export function PowerSection({ device, node }: PowerSectionProps) {
  const change = useChangePower();
  const waking = useWake(device);
  const asking = useIsMutating({ mutationKey: deviceKeys.power(device.id) }) > 0;
  const devices = useItemsOf(useDevices(), t`devices`);
  const now = useNow();
  const helper = whoWakes(device, devices, now);
  const wake = wakeRowOf(device, waking.waking, helper);
  const power = powerRowOf(device);
  return (
    <YStack gap="$2">
      <Group>
        <Row
          title={wake.title}
          detail={wake.detail}
          icon="power"
          busy={wake.busy ?? false}
          disabled={wake.disabled ?? false}
          trailing={null}
          onPress={waking.wake}
        />
        {offersPower(device, node) ? (
          <Row
            title={power.title}
            detail={power.detail}
            icon="sleep"
            busy={power.busy === true || asking}
            disabled={power.disabled ?? false}
            onPress={(event) => showMenu(device.displayName, powerMenu(device, change), event)}
          />
        ) : null}
      </Group>
      <NoticeArea
        notice={noticeOf(device) ?? wakeNotice(waking)}
        busy={asking}
        insist={(action) => change(device, action, true)}
      />
    </YStack>
  );
}
