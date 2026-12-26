import type { Device } from '@tsynapse/api';
import { Laptop, Monitor, Server, Smartphone, Tablet } from '@tamagui/lucide-icons';
import { faded, PlatformIcon } from '@tsynapse/ui';
import { Text, View } from 'tamagui';

import { Character } from './characters/character';
import { characterOf, type CharacterOption } from './characters/characters';
import type { CharacterState } from './characters/poses';
import { useWorkingAgents } from './characters/use-working-agents';
import { kindOf, type DeviceKind } from './device-facts';

export const pictures: Readonly<Record<DeviceKind, typeof Monitor>> = {
  phone: Smartphone,
  tablet: Tablet,
  laptop: Laptop,
  desktop: Monitor,
  server: Server,
  unknown: Monitor,
};

const size = 40;
const systemSize = 14;
const smallSystemSize = 12;

type DeviceProps = { readonly device: Device };

function HubMark() {
  return (
    <View
      aria-hidden
      position="absolute"
      t={-9}
      l={-6}
      px={5}
      rounded="$round"
      borderWidth={1}
      borderColor="$borderStrong"
      bg="$surface"
    >
      <Text fontSize="$0.5" lineHeight={14} fontWeight="600" color="$textMuted">
        Hub
      </Text>
    </View>
  );
}

function SystemMark({ device }: DeviceProps) {
  return (
    <View
      position="absolute"
      r={-4}
      b={-4}
      width={systemSize + 6}
      height={systemSize + 6}
      items="center"
      justify="center"
      rounded="$round"
      bg="$surface"
    >
      <PlatformIcon platform={device.os} size={systemSize} />
    </View>
  );
}

export function KindPicture({ device }: DeviceProps) {
  const Picture = pictures[kindOf(device)];
  return (
    <View
      width={size}
      height={size}
      items="center"
      justify="center"
      rounded="$4"
      bg="$control"
      opacity={device.online ? 1 : faded.past}
    >
      <Picture size={22} strokeWidth={1.7} color="$color" />
    </View>
  );
}

function stateOf({ online }: Device, workingAgents: number): CharacterState {
  if (!online) return 'offline';
  return workingAgents > 0 ? 'working' : 'online';
}

type CharacterMarkProps = DeviceProps & { readonly character: CharacterOption };

function CharacterMark({ device, character }: CharacterMarkProps) {
  const workingAgents = useWorkingAgents(device);
  return (
    <View mr="$1">
      <Character character={character} state={stateOf(device, workingAgents)} />
      <View position="absolute" r={-9} b={0}>
        <PlatformIcon platform={device.os} size={smallSystemSize} />
      </View>
    </View>
  );
}

export function DeviceMark({ device }: DeviceProps) {
  const character = characterOf(device.config.character);
  return (
    <View>
      {character ? (
        <CharacterMark device={device} character={character} />
      ) : (
        <>
          <KindPicture device={device} />
          <SystemMark device={device} />
        </>
      )}
      {device.hostsHub ? <HubMark /> : null}
    </View>
  );
}
