import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Group, Row } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { characterOf } from '@/characters/characters';
import { TestPhoneSwitch } from '@/features/test-phones/test-phone-switch';
import { AgentWatchSwitch } from '@/features/terminals/watch/agent-watch-switch';
import { openSheet } from '@/sheets/open-sheet';

import { agentUse } from './agent-use';
import { alwaysOn } from './always-on';
import { openCharacters } from './characters/character-sheet';
import { ComputerSection } from './computer-section';
import { ConfigChoice } from './config-choice';
import { ConfigSwitches } from './config-switches';
import { adbAddress, adbPortOf, isAndroid, isComputer } from './device-facts';
import { macAddressOf } from './mac-address';
import { NewSessionsChoice } from './new-sessions-choice';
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
          title={t`MAC address`}
          detail={macAddress ?? t`Not set, Wake on LAN needs it`}
          icon="macAddress"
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
          title={t`Rename`}
          icon="rename"
          onPress={() => void openSheet('device-name-sheet', { deviceId })}
        />
        {config.character ? (
          <Row
            title={t`Character`}
            detail={characterOf(config.character)?.label ?? t`None`}
            icon="character"
            onPress={() => openCharacters(deviceId)}
          />
        ) : null}
        {isAndroid(device) ? (
          <Row
            title={t`ADB port`}
            detail={adbAddress(device) ? String(adbPortOf(device)) : t`Not set`}
            icon="adb"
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
      {isComputer(device) ? <NewSessionsChoice device={device} /> : null}
      {isComputer(device) ? <AgentWatchSwitch device={device} /> : null}
      <TestPhoneSwitch device={device} />
      <TurnOnPower device={device} />
      <ComputerSection device={device} now={now} />
    </YStack>
  );
}
