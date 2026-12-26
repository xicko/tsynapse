import type { Device } from '@tsynapse/api';
import {
  Bot,
  IdCard,
  Info,
  Package,
  PawPrint,
  Pencil,
  Plug,
  ScreenShare,
  Smartphone,
} from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { SheetManager } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { usePhonesOnCable } from '@/features/remote/adb-connections';
import { openScreen, openShell } from '@/features/remote/open-shell';
import { TestPhoneSwitch } from '@/features/test-phones/test-phone-switch';

import { agentUseTitle } from './agent-use';
import { openAgentUse } from './agent-use-sheet';
import { alwaysOnTitle } from './always-on';
import { openAlwaysOn } from './always-on-sheet';
import { openCharacters } from './characters/character-sheet';
import { characterOf } from './characters/characters';
import { ConfigSwitches } from './config-switches';
import { CopyRow } from './copy-button';
import { adbAddress, adbPortOf, isAndroid, isComputer, mainAddress, ownerOf } from './device-facts';
import { useDevices } from './devices-queries';
import { macAddressOf } from './mac-address';
import { NeedsProgram } from './power/needs-program';
import { PowerSection } from './power/power-section';
import { RemoteDesktopRow } from './remote-desktop-row';
import { RingRows } from './ring-rows';
import { WakeButton } from './wake-button';
import { TileRow } from './waking/tile-row';

type ControlsProps = {
  readonly device: Device;
  readonly leave?: () => Promise<unknown>;
  readonly opensScreen?: boolean;
};

const stay = () => Promise.resolve();

function AndroidControls({ device, leave = stay }: ControlsProps) {
  const address = adbAddress(device);
  const { phones } = usePhonesOnCable(address === undefined);
  const isOnCable = phones?.has(device.id) ?? false;
  return (
    <>
      {device.current ? null : <RingRows device={device} />}
      <Row
        title={address ? `ADB port: ${adbPortOf(device)}` : 'Set ADB port'}
        icon={IdCard}
        onPress={() =>
          void SheetManager.show('adb-port-sheet', { payload: { deviceId: device.id } })
        }
      />
      {address || isOnCable ? (
        <>
          <Row
            title="Phone control"
            icon={Smartphone}
            onPress={() => void leave().then(() => openShell(device.id))}
          />
          <Row
            title="See the screen"
            icon={ScreenShare}
            onPress={() => void leave().then(() => openScreen(device.id))}
          />
        </>
      ) : null}
    </>
  );
}

function PowerWithoutProgram({ device }: ControlsProps) {
  const thisOne = useDevices().data?.find(({ current }) => current);
  const isOurs = thisOne === undefined || ownerOf(thisOne) === ownerOf(device);
  if (device.online) return isOurs ? <NeedsProgram device={device} /> : null;
  return macAddressOf(device) ? <WakeButton device={device} /> : null;
}

type ComputerProps = ControlsProps & { readonly hasPower: boolean; readonly hasTsyn: boolean };

function ComputerControls({
  device,
  leave = stay,
  opensScreen = false,
  hasPower,
  hasTsyn,
}: ComputerProps) {
  const macAddress = macAddressOf(device);
  const isSomewhereElse = !device.current && !device.hostsHub;
  return (
    <>
      {isSomewhereElse && !hasPower ? <PowerWithoutProgram device={device} /> : null}
      <TileRow device={device} />
      <RemoteDesktopRow device={device} leave={leave} startsNow={opensScreen} />
      {hasTsyn ? (
        <Row
          title="Installed programs"
          icon={Package}
          onPress={() =>
            void leave().then(() =>
              router.push({
                pathname: '/devices/programs/[deviceId]',
                params: { deviceId: device.id },
              }),
            )
          }
        />
      ) : null}
      {device.hostsHub ? null : (
        <Row
          title={macAddress ? `MAC address: ${macAddress}` : 'Set MAC address for Wake on LAN'}
          icon={IdCard}
          onPress={() =>
            void SheetManager.show('mac-address-sheet', { payload: { deviceId: device.id } })
          }
        />
      )}
      {device.config.alwaysOn && !device.hostsHub ? (
        <Row
          title="Always on"
          detail={alwaysOnTitle(device.config.alwaysOn)}
          icon={Plug}
          onPress={() => openAlwaysOn(device.id)}
        />
      ) : null}
    </>
  );
}

export function DeviceControls({ device, leave, opensScreen }: ControlsProps) {
  const address = mainAddress(device);
  const node = useNodes().data?.find(({ id }) => id === device.id);
  const hasPower =
    isComputer(device) && !device.hostsHub && (node !== undefined || device.power !== undefined);
  return (
    <YStack gap="$3">
      {hasPower ? <PowerSection device={device} node={node} /> : null}
      <Group>
        {leave ? (
          <Row
            title="Details"
            icon={Info}
            onPress={() =>
              void leave().then(() =>
                router.push({
                  pathname: '/devices/[deviceId]',
                  params: { deviceId: device.id },
                }),
              )
            }
          />
        ) : null}
        {address ? <CopyRow label="Copy IP" text={address} /> : null}
        <Row
          title="Rename"
          icon={Pencil}
          onPress={() =>
            void SheetManager.show('device-name-sheet', { payload: { deviceId: device.id } })
          }
        />
        {device.config.character ? (
          <Row
            title="Character"
            detail={characterOf(device.config.character)?.label ?? 'None'}
            icon={PawPrint}
            onPress={() => openCharacters(device.id)}
          />
        ) : null}
        {isAndroid(device) ? <AndroidControls device={device} leave={leave} /> : null}
        {isComputer(device) ? (
          <ComputerControls
            device={device}
            leave={leave}
            opensScreen={opensScreen}
            hasPower={hasPower}
            hasTsyn={node !== undefined}
          />
        ) : null}
        {device.config.agentUse && !device.belongsToOther ? (
          <Row
            title="What agents may do"
            detail={agentUseTitle(device.config.agentUse)}
            icon={Bot}
            onPress={() => openAgentUse(device.id)}
          />
        ) : null}
      </Group>
      <ConfigSwitches device={device} />
      <TestPhoneSwitch device={device} />
    </YStack>
  );
}
