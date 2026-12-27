import type { Device } from '@tsynapse/api';
import { IdCard, Package, PawPrint, Pencil, ScreenShare, Smartphone } from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { useNode } from '@/features/nodes/nodes-queries';
import { usePhonesOnCable } from '@/features/remote/adb-connections';
import { openScreen, openShell } from '@/features/remote/open-shell';
import { TestPhoneSwitch } from '@/features/test-phones/test-phone-switch';
import { openSheet } from '@/sheets/open-sheet';

import { agentUse } from './agent-use';
import { alwaysOn } from './always-on';
import { openCharacters } from './characters/character-sheet';
import { characterOf } from './characters/characters';
import { ConfigChoice } from './config-choice';
import { ConfigSwitches } from './config-switches';
import { CopyRow } from './copy-button';
import { adbAddress, adbPortOf, isAndroid, isComputer, mainAddress, ownerOf } from './device-facts';
import { useDevices } from './devices-queries';
import { macAddressOf } from './mac-address';
import { NeedsProgram } from './power/needs-program';
import { PowerSection } from './power/power-section';
import { RemoteDesktopRow } from './remote-desktop-row';
import { RingRows } from './ring-rows';
import { TellUseSwitch } from './tell-use-switch';
import { WakeButton } from './wake-button';
import { TileRow } from './waking/tile-row';

type ControlsProps = { readonly device: Device };

function AndroidControls({ device }: ControlsProps) {
  const address = adbAddress(device);
  const { phones } = usePhonesOnCable(address === undefined);
  const isOnCable = phones?.has(device.id) ?? false;
  return (
    <>
      {device.current ? null : <RingRows device={device} />}
      <Row
        title={address ? `ADB port: ${adbPortOf(device)}` : 'Set ADB port'}
        icon={IdCard}
        onPress={() => void openSheet('adb-port-sheet', { deviceId: device.id })}
      />
      {address || isOnCable ? (
        <>
          <Row title="Phone control" icon={Smartphone} onPress={() => openShell(device.id)} />
          <Row title="See the screen" icon={ScreenShare} onPress={() => openScreen(device.id)} />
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

function ComputerControls({ device, hasPower, hasTsyn }: ComputerProps) {
  const macAddress = macAddressOf(device);
  const isSomewhereElse = !device.current && !device.hostsHub;
  return (
    <>
      {isSomewhereElse && !hasPower ? <PowerWithoutProgram device={device} /> : null}
      <TileRow device={device} />
      <RemoteDesktopRow device={device} />
      {hasTsyn ? (
        <Row
          title="Installed programs"
          icon={Package}
          onPress={() =>
            router.push({
              pathname: '/devices/programs/[deviceId]',
              params: { deviceId: device.id },
            })
          }
        />
      ) : null}
      {device.hostsHub ? null : (
        <Row
          title={macAddress ? `MAC address: ${macAddress}` : 'Set MAC address for Wake on LAN'}
          icon={IdCard}
          onPress={() => void openSheet('mac-address-sheet', { deviceId: device.id })}
        />
      )}
    </>
  );
}

export function DeviceControls({ device }: ControlsProps) {
  const address = mainAddress(device);
  const node = useNode(device.id);
  const hasPower =
    isComputer(device) && !device.hostsHub && (node !== undefined || device.power !== undefined);
  return (
    <YStack gap="$3">
      {hasPower ? <PowerSection device={device} node={node} /> : null}
      <Group>
        {address ? <CopyRow label="Copy IP" text={address} /> : null}
        <Row
          title="Rename"
          icon={Pencil}
          onPress={() => void openSheet('device-name-sheet', { deviceId: device.id })}
        />
        {device.config.character ? (
          <Row
            title="Character"
            detail={characterOf(device.config.character)?.label ?? 'None'}
            icon={PawPrint}
            onPress={() => openCharacters(device.id)}
          />
        ) : null}
        {isAndroid(device) ? <AndroidControls device={device} /> : null}
        {isComputer(device) ? (
          <ComputerControls device={device} hasPower={hasPower} hasTsyn={node !== undefined} />
        ) : null}
      </Group>
      <ConfigSwitches device={device} />
      <TellUseSwitch device={device} />
      {device.config.alwaysOn && isComputer(device) && !device.hostsHub ? (
        <ConfigChoice device={device} question={alwaysOn} selected={device.config.alwaysOn} />
      ) : null}
      {device.config.agentUse && !device.belongsToOther ? (
        <ConfigChoice device={device} question={agentUse} selected={device.config.agentUse} />
      ) : null}
      <TestPhoneSwitch device={device} />
    </YStack>
  );
}
