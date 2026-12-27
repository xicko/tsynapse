import type { Device } from '@tsynapse/api';
import { IdCard, PawPrint, Pencil } from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { TestPhoneSwitch } from '@/features/test-phones/test-phone-switch';
import { AgentWatchSwitch } from '@/features/terminals/watch/agent-watch-switch';
import { openSheet } from '@/sheets/open-sheet';

import { agentUse } from './agent-use';
import { alwaysOn } from './always-on';
import { openCharacters } from './characters/character-sheet';
import { characterOf } from './characters/characters';
import { ComputerSection } from './computer-section';
import { ConfigChoice } from './config-choice';
import { ConfigSwitches } from './config-switches';
import { adbAddress, adbPortOf, isAndroid, isComputer } from './device-facts';
import { macAddressOf } from './mac-address';
import { TurnOnPower } from './power/turn-on-power';
import { TellUseSwitch } from './tell-use-switch';
import { TileRow } from './waking/tile-row';

type DeviceProps = { readonly device: Device };

function ComputerRows({ device }: DeviceProps) {
  const macAddress = macAddressOf(device);
  return (
    <>
      <TileRow device={device} />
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

export function DeviceSettings({ device, now }: DeviceProps & { readonly now: number }) {
  const { id: deviceId, config, hostsHub, belongsToOther } = device;
  const mayStayOn = isComputer(device) && !hostsHub;
  return (
    <YStack gap="$4">
      <Group>
        <Row
          title="Rename"
          icon={Pencil}
          onPress={() => void openSheet('device-name-sheet', { deviceId })}
        />
        {config.character ? (
          <Row
            title="Character"
            detail={characterOf(config.character)?.label ?? 'None'}
            icon={PawPrint}
            onPress={() => openCharacters(deviceId)}
          />
        ) : null}
        {isAndroid(device) ? (
          <Row
            title={adbAddress(device) ? `ADB port: ${adbPortOf(device)}` : 'Set ADB port'}
            icon={IdCard}
            onPress={() => void openSheet('adb-port-sheet', { deviceId })}
          />
        ) : null}
        {isComputer(device) ? <ComputerRows device={device} /> : null}
      </Group>
      <ConfigSwitches device={device} />
      <TellUseSwitch device={device} />
      {config.alwaysOn && mayStayOn ? (
        <ConfigChoice device={device} question={alwaysOn} selected={config.alwaysOn} />
      ) : null}
      {config.agentUse && !belongsToOther ? (
        <ConfigChoice device={device} question={agentUse} selected={config.agentUse} />
      ) : null}
      {isComputer(device) ? <AgentWatchSwitch device={device} /> : null}
      <TestPhoneSwitch device={device} />
      <TurnOnPower device={device} />
      <ComputerSection device={device} now={now} />
    </YStack>
  );
}
