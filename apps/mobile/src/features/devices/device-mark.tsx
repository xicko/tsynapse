import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Laptop, Monitor, Server, Smartphone, Tablet } from '@tamagui/lucide-icons';
import { faded, PlatformIcon, scale, Text } from '@tsynapse/ui';
import { View } from 'tamagui';

import { Character } from '@/characters/character';
import { characterOf, type CharacterOption } from '@/characters/characters';
import { useIsGlad } from '@/characters/gladness';
import { stateWhile } from '@/characters/poses';

import { useWorkingAgents } from './characters/use-working-agents';
import { kindOf, type DeviceKind } from './device-facts';
import { wakeResultOf } from './wake-result';

export const pictures: Readonly<Record<DeviceKind, typeof Monitor>> = {
  phone: Smartphone,
  tablet: Tablet,
  laptop: Laptop,
  desktop: Monitor,
  server: Server,
  unknown: Monitor,
};

const size = scale.size[7];
const systemSize = scale.icon.small;
const aroundSystem = systemSize + scale.size['1.5'];

type DeviceProps = { readonly device: Device };

function HubMark() {
  return (
    <View
      aria-hidden
      position="absolute"
      t="$-2"
      l="$-1.5"
      px="$1"
      rounded="$round"
      borderWidth="$line.hairline"
      borderColor="$borderStrong"
      bg="$surface"
    >
      <Text fontSize="$0.5" lineHeight="$0.5" fontWeight="600" color="$textMuted">{t`Hub`}</Text>
    </View>
  );
}

function SystemMark({ device }: DeviceProps) {
  return (
    <View
      position="absolute"
      r="$-1"
      b="$-1"
      width={aroundSystem}
      height={aroundSystem}
      items="center"
      justify="center"
      rounded="$round"
      bg="$surface"
    >
      <PlatformIcon platform={device.os} size={systemSize} />
    </View>
  );
}

export function KindIcon({ device }: DeviceProps) {
  const Picture = pictures[kindOf(device)];
  return <Picture size="$icon.standard" color="$textMuted" />;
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
      <Picture size={scale.icon.large} strokeWidth={scale.line.fine} color="$color" />
    </View>
  );
}

type DeviceMarkProps = DeviceProps & { readonly comesClose?: boolean };
type CharacterMarkProps = DeviceMarkProps & { readonly character: CharacterOption };

function CharacterMark({ device, character, comesClose = false }: CharacterMarkProps) {
  const state = stateWhile({
    online: device.online,
    isWaking: wakeResultOf(device)?.open === true,
    isGlad: useIsGlad(device.id),
    isAtWork: useWorkingAgents(device) > 0,
    isInUse: device.inUseSince !== undefined,
  });
  return (
    <View mr="$1">
      <Character
        character={character}
        state={state}
        asleepSince={device.lastSeenAt}
        comesClose={comesClose}
      />
      <View position="absolute" r="$-2" b={0}>
        <PlatformIcon platform={device.os} size={systemSize} />
      </View>
    </View>
  );
}

export function DeviceMark({ device, comesClose = false }: DeviceMarkProps) {
  const character = characterOf(device.config.character);
  return (
    <View>
      {character ? (
        <CharacterMark device={device} character={character} comesClose={comesClose} />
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
