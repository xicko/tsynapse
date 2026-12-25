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
import { firstRowOf, noticeOf, offersPower, restRowOf, type Notice } from './power-view';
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
          <Button minH={44} busy={busy} onPress={() => insist(anyway)}>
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
  const powerKey = deviceKeys.power(device.id);
  const asking = useIsMutating({ mutationKey: powerKey }) > 0;
  const askingToSleep = useIsMutating({ mutationKey: [...powerKey, 'sleep'] }) > 0;
  const [helps, setHelps] = useState(false);
  const allowed = offersPower(device, node);
  const { data: devices = [] } = useDevices();
  const now = useNow();
  const helper = whoWakes(device, devices, now);
  const first = firstRowOf(device, { allowed, waking: waking.waking, helper });
  const rest = restRowOf(device, allowed);
  const wakes = first.does === 'wake';
  const isHelp = rest.does === 'help';
  return (
    <YStack gap="$2">
      <Group>
        <Row
          title={first.title}
          detail={first.detail}
          icon={wakes ? Power : Moon}
          busy={first.busy === true || askingToSleep}
          disabled={first.disabled ?? false}
          trailing={null}
          onPress={() => (wakes ? waking.wake() : change(device, 'sleep'))}
        />
        <Row
          title={rest.title}
          icon={isHelp ? CircleHelp : Power}
          busy={rest.busy === true || (asking && !askingToSleep)}
          disabled={rest.disabled ?? false}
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
