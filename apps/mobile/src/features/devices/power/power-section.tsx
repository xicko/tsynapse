import type { Device, Node } from '@tsynapse/api';
import { useIsMutating } from '@tanstack/react-query';
import { CircleHelp, Moon, Power } from '@tamagui/lucide-icons';
import { Button, Group, Reveal, Row, showMenu } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';
import { useNow } from '@/time/use-now';

import { CopyRow } from '../copy-button';
import { useDevices } from '../devices-queries';
import { deviceKeys } from '../keys';
import { useWake } from '../use-wake';
import { whoWakes } from '../wake-help';
import { powerMenu } from './power-menu';
import { noticeOf, offersPower, powerRowOf, wakeRowOf, type Notice } from './power-view';
import { actionNames } from './power-words';
import { commandToTurnOn, howToTurnOn } from './turn-on';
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
            {`${actionNames[anyway]} anyway`}
          </Button>
        ) : null}
      </YStack>
    </Reveal>
  );
}

function Help({ device, node }: { readonly device: Device; readonly node: Node }) {
  const command = commandToTurnOn(node);
  return (
    <YStack gap="$2">
      <Text fontSize="$2" color="$textMuted">
        {howToTurnOn(device, node)}
      </Text>
      <Text fontSize="$2" color="$color" select="text">
        {command}
      </Text>
      <Group>
        <CopyRow label="Copy the command" text={command} />
      </Group>
    </YStack>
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
  const [helps, setHelps] = useState(false);
  const allowed = offersPower(device, node);
  const { data: devices = [] } = useDevices();
  const now = useNow();
  const helper = whoWakes(device, devices, now);
  const wake = wakeRowOf(device, waking.waking, helper);
  const power = powerRowOf(device, allowed);
  const isHelp = power.does === 'help';
  return (
    <YStack gap="$2">
      <Group>
        <Row
          title={wake.title}
          detail={wake.detail}
          icon={Power}
          busy={wake.busy ?? false}
          disabled={wake.disabled ?? false}
          trailing={null}
          onPress={waking.wake}
        />
        <Row
          title={power.title}
          detail={power.detail}
          icon={isHelp ? CircleHelp : Moon}
          busy={power.busy === true || asking}
          disabled={power.disabled ?? false}
          onPress={(event) =>
            isHelp
              ? setHelps(!helps)
              : showMenu(device.displayName, powerMenu(device, change), event)
          }
        />
      </Group>
      <Reveal open={isHelp && helps} inGap="$2">
        {node ? <Help device={device} node={node} /> : null}
      </Reveal>
      <NoticeArea
        notice={noticeOf(device) ?? wakeNotice(waking)}
        busy={asking}
        insist={(action) => change(device, action, true)}
      />
    </YStack>
  );
}
