import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Button, Group, Problem, Reveal, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { CopyRow } from '@/components/copy-button';
import { CameraRow } from '@/features/camera/camera-row';
import { ComputerCommands } from '@/features/jobs/computer-commands';
import { MockLocationRow } from '@/features/mock-location/mock-location-row';
import { useNode, useNodes } from '@/features/nodes/nodes-queries';
import { useChats } from '@/features/notes/notes-queries';
import { openAddress } from '@/features/notes/open-address';
import { openChat } from '@/features/notes/open-chat';
import { usePhonesOnCable } from '@/features/remote/adb-connections';
import { openScreen, openShell } from '@/features/remote/open-shell';
import { useTellMissing } from '@/queries/missing-parts';

import { BatteryChart } from './battery/battery-chart';
import { BatteryBar } from './battery-bar';
import { isAndroid, isComputer, mainAddress, ownerOf, takesControl } from './device-facts';
import { keyWarning, machinesPage } from './device-key';
import { useDevices } from './devices-queries';
import { DiskSection } from './disk-section';
import { FactFold, FactRow, FactSection } from './fact-section';
import { useIsOwn } from './history/use-is-own';
import { LostLineNote } from './lost-line-note';
import { LostPhone } from './lost-phone';
import { NotBackSection } from './not-back/not-back-section';
import { macAddressOf } from './mac-address';
import { OnlookersNote } from './onlookers-note';
import { PhoneStorage } from './phone-storage';
import { MoreWithProgram, NeedsProgram } from './power/needs-program';
import { PowerSection } from './power/power-section';
import { offersPower } from './power/power-view';
import { RemoteDesktopRow } from './remote-desktop-row';
import { VitalSection } from './vitals/vital-section';
import { WakeButton } from './wake-button';

type DeviceProps = { readonly device: Device };
type NowProps = DeviceProps & { readonly now: number };

function KeyWarning({ device, now }: NowProps) {
  const warning = keyWarning(device, now);
  if (!warning) return null;
  return (
    <YStack gap="$2">
      <Problem
        lasts
      >{t`${warning}. Log in to Tailscale on this device again, or turn off key expiry for it.`}</Problem>
      <Button
        onPress={() => void openAddress(machinesPage)}
      >{t`Open the Tailscale console`}</Button>
    </YStack>
  );
}

function PhoneRows({ device }: DeviceProps) {
  const isKnown = takesControl(device);
  const { phones } = usePhonesOnCable(!isKnown);
  const isOnCable = phones?.has(device.id) ?? false;
  return (
    <Reveal open={isKnown || isOnCable}>
      <Row title={t`Phone control`} icon="phone" onPress={() => openShell(device.id)} />
      <Row title={t`See the screen`} icon="screen" onPress={() => openScreen(device.id)} />
    </Reveal>
  );
}

function useIsOurs(device: Device): boolean {
  const thisOne = useDevices().data?.find(({ current }) => current);
  return thisOne === undefined || ownerOf(thisOne) === ownerOf(device);
}

function PowerWithoutProgram({ device }: DeviceProps) {
  const isOurs = useIsOurs(device);
  if (device.online) return isOurs ? <NeedsProgram device={device} /> : null;
  return macAddressOf(device) ? <WakeButton device={device} /> : null;
}

function ChatRow({ device }: DeviceProps) {
  const query = useChats();
  useTellMissing(query, t`chat`);
  return (
    <Reveal open={query.data?.some(({ deviceId }) => deviceId === device.id) ?? false}>
      <Row title={t`Chat`} icon="messages" onPress={() => openChat(device.id)} />
    </Reveal>
  );
}

type ComputerProps = DeviceProps & { readonly hasPower: boolean; readonly hasTsyn: boolean };

function ComputerRows({ device, hasPower, hasTsyn }: ComputerProps) {
  const isSomewhereElse = !device.current && !device.hostsHub;
  const isOurs = useIsOurs(device);
  const isMissing = useNodes().data !== undefined && !hasTsyn;
  return (
    <>
      <Reveal open={isSomewhereElse && !hasPower} follows>
        <PowerWithoutProgram device={device} />
      </Reveal>
      <Reveal open={!isSomewhereElse && isMissing && isOurs}>
        <MoreWithProgram device={device} />
      </Reveal>
      <RemoteDesktopRow device={device} />
      <CameraRow deviceId={device.id} isOurs={isOurs} />
      <Reveal open={hasTsyn}>
        <Row
          title={t`Installed programs`}
          icon="programs"
          onPress={() =>
            router.push({
              pathname: '/devices/programs/[deviceId]',
              params: { deviceId: device.id },
            })
          }
        />
      </Reveal>
    </>
  );
}

function BatterySection({ device, now }: NowProps) {
  const isOwn = useIsOwn(device);
  const { battery } = device;
  return (
    <FactSection title={t`Battery`}>
      {battery ? (
        <BatteryBar battery={battery} now={now} />
      ) : (
        <FactRow label={t`Level`} icon="level" value={t`Not reported`} />
      )}
      {battery && isOwn ? (
        <FactFold title={t`The last 7 days`} icon="history">
          <BatteryChart device={device} />
        </FactFold>
      ) : null}
    </FactSection>
  );
}

export function DeviceNow({ device, now }: NowProps) {
  const address = mainAddress(device);
  const node = useNode(device.id);
  const hasTsyn = node !== undefined || device.power !== undefined;
  const hasPower = isComputer(device) && !device.hostsHub && hasTsyn;
  return (
    <YStack gap="$4">
      <KeyWarning device={device} now={now} />
      <OnlookersNote device={device} now={now} />
      <LostLineNote device={device} />
      <NotBackSection device={device} now={now} onlyIf="in time" />
      <Reveal open={hasPower && (!device.online || offersPower(device, node))} inGap="$4">
        <PowerSection device={device} node={node} />
      </Reveal>
      <Group>
        <ChatRow device={device} />
        {isAndroid(device) ? <PhoneRows device={device} /> : null}
        {isAndroid(device) ? <MockLocationRow deviceId={device.id} now={now} /> : null}
        {isComputer(device) ? (
          <ComputerRows device={device} hasPower={hasPower} hasTsyn={hasTsyn} />
        ) : null}
        {address ? <CopyRow label={t`Copy IP`} text={address} /> : null}
      </Group>
      <LostPhone device={device} now={now} />
      <ComputerCommands deviceId={device.id} now={now} onlyIf="in time" />
      <VitalSection device={device} onlyIf="in time" />
      {device.battery || !isComputer(device) ? <BatterySection device={device} now={now} /> : null}
      <DiskSection device={device} now={now} />
      <PhoneStorage device={device} now={now} />
      <NotBackSection device={device} now={now} onlyIf="late" />
      <VitalSection device={device} onlyIf="late" />
      <ComputerCommands deviceId={device.id} now={now} onlyIf="late" />
    </YStack>
  );
}
