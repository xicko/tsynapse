import type { Device } from '@tsynapse/api';
import { BottomSheet, useShowsDialogs } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { styled, Text, View, XStack, YStack } from 'tamagui';

import { reachable } from '@/components/reachable';
import { SheetScroll } from '@/components/sheet-scroll';
import { failureMessage } from '@/hub/failure';

import { useConfigSwitch, useUnsavedConfig } from '../device-config';
import { KindPicture } from '../device-mark';
import { useDevice, useDevices } from '../devices-queries';
import { Problem } from '../problem';

import { Character } from './character';
import { characterOf, characters, noCharacter } from './characters';

const sheetId = 'character-sheet';
const previewSize = 96;

type CharacterRequest = { readonly deviceId: string };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'character-sheet': SheetDefinition<{ payload: CharacterRequest }>;
  }
}

export function openCharacters(deviceId: string): void {
  void SheetManager.show(sheetId, { payload: { deviceId } });
}

const Tile = styled(YStack, {
  tag: 'button',
  role: 'radio',
  width: '100%',
  items: 'center',
  gap: '$1',
  py: '$2',
  borderWidth: 1,
  borderColor: 'transparent',
  rounded: '$4',
  bg: 'transparent',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: {
    outlineColor: '$outlineColor',
    outlineStyle: 'solid',
    outlineWidth: 2,
    outlineOffset: -2,
  },
  variants: {
    chosen: {
      true: {
        bg: '$accentSurface',
        borderColor: '$accentText',
        hoverStyle: { bg: '$accentSurface' },
        pressStyle: { bg: '$accentSurface' },
      },
    },
  } as const,
});

type ChoiceProps = {
  readonly label: string;
  readonly wornBy?: string | undefined;
  readonly chosen: boolean;
  readonly onChoose: () => void;
  readonly children: ReactNode;
};

function CharacterChoice({ label, wornBy, chosen, onChoose, children }: ChoiceProps) {
  const share = useShowsDialogs() ? '20%' : '25%';
  return (
    <View width={share} p="$0.5">
      <Tile
        {...reachable}
        chosen={chosen}
        aria-checked={chosen}
        aria-label={wornBy ? `${label}, also ${wornBy}` : label}
        onPress={onChoose}
      >
        <View grow={1} items="center" justify="center">
          {children}
        </View>
        <Text fontSize="$1" text="center" numberOfLines={1} color="$color">
          {label}
        </Text>
        {wornBy ? (
          <Text fontSize="$1" text="center" numberOfLines={1} color="$textMuted">
            {wornBy}
          </Text>
        ) : null}
      </Tile>
    </View>
  );
}

function othersWith(name: string, own: string, devices: readonly Device[]): string | undefined {
  const others = devices.filter(({ id, config }) => id !== own && config.character === name);
  return others.map(({ displayName }) => displayName).join(', ') || undefined;
}

function CharacterChoices({ device }: { readonly device: Device }) {
  const { data: devices = [] } = useDevices();
  const { change: unsaved } = useUnsavedConfig()(device.id);
  const { change, error } = useConfigSwitch(device.id);
  const own = unsaved.character ?? device.config.character;
  const shown = characterOf(own);
  const choose = (name: string) => {
    if (name !== own) change({ character: name });
  };
  return (
    <SheetScroll>
      <XStack items="center" gap="$3">
        {shown ? (
          <Character character={shown} state="online" size={previewSize} />
        ) : (
          <KindPicture device={device} />
        )}
        <Text flex={1} fontSize="$2" color="$textMuted">
          It walks while agents work on the device, and sleeps while the device is offline.
        </Text>
      </XStack>
      <Problem message={error ? failureMessage(error) : undefined} />
      <XStack role="radiogroup" aria-label="Character" flexWrap="wrap" mx="$-0.5">
        {characters.map((character) => (
          <CharacterChoice
            key={character.name}
            label={character.label}
            wornBy={othersWith(character.name, device.id, devices)}
            chosen={character.name === own}
            onChoose={() => choose(character.name)}
          >
            <Character character={character} state="online" moves={character.name === own} />
          </CharacterChoice>
        ))}
        <CharacterChoice
          label="None"
          chosen={own === noCharacter}
          onChoose={() => choose(noCharacter)}
        >
          <KindPicture device={device} />
        </CharacterChoice>
      </XStack>
    </SheetScroll>
  );
}

export function CharacterSheet({ payload }: SheetProps<'character-sheet'>) {
  const { data: device } = useDevice(payload?.deviceId ?? '');
  return (
    <BottomSheet id={sheetId} title="Character" subtitle={device?.displayName}>
      {device ? <CharacterChoices device={device} /> : null}
    </BottomSheet>
  );
}
