import type { Device } from '@tsynapse/api';
import { BottomSheet, Problem, scale, useShowsDialogs } from '@tsynapse/ui';
import { RadioGroup } from '@tsynapse/ui/choices/radio';
import { RadioTile } from '@tsynapse/ui/choices/radio-tile';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { reachable } from '@/components/reachable';
import { failureMessage } from '@/hub/failure';
import { openSheet } from '@/sheets/open-sheet';

import { useConfigSwitch, useUnsavedConfig } from '../device-config';
import { KindPicture } from '../device-mark';
import { useDevice, useDevices } from '../devices-queries';

import { Character } from './character';
import { characterOf, characters, noCharacter } from './characters';

const sheetId = 'character-sheet';
const previewSize = scale.size[11];

type CharacterRequest = { readonly deviceId: string };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'character-sheet': SheetDefinition<{ payload: CharacterRequest }>;
  }
}

export function openCharacters(deviceId: string): void {
  void openSheet(sheetId, { deviceId });
}

function Place({ children }: { readonly children: ReactNode }) {
  return (
    <View width={useShowsDialogs() ? '20%' : '25%'} p="$0.5">
      {children}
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
  return (
    <>
      <XStack items="center" gap="$3">
        {shown ? (
          <Character character={shown} state="online" size={previewSize} />
        ) : (
          <KindPicture device={device} />
        )}
      </XStack>
      <Problem>{error ? failureMessage(error) : undefined}</Problem>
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
    </>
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
