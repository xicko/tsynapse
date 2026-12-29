import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { BottomSheet, growthOfLetters, Problem, scale, useShowsDialogs } from '@tsynapse/ui';
import { RadioGroup } from '@tsynapse/ui/choices/radio';
import { RadioTile } from '@tsynapse/ui/choices/radio-tile';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { Character } from '@/characters/character';
import { characterOf, characters, noCharacter } from '@/characters/characters';
import { failureMessage } from '@/hub/failure';
import { openSheet } from '@/sheets/open-sheet';
import { useItemsOf } from '@/queries/items-of';

import { useConfigSwitch, useUnsavedConfig } from '../device-config';
import { KindPicture } from '../device-mark';
import { useDevice, useDevices } from '../devices-queries';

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
  const usual = useShowsDialogs() ? 5 : 4;
  const inARow = Math.max(2, Math.ceil(usual / growthOfLetters()));
  return (
    <View width={`${100 / inARow}%`} p="$0.5">
      {children}
    </View>
  );
}

function othersWith(name: string, own: string, devices: readonly Device[]): string | undefined {
  const others = devices.filter(({ id, config }) => id !== own && config.character === name);
  return others.map(({ displayName }) => displayName).join(', ') || undefined;
}

function CharacterChoices({ device }: { readonly device: Device }) {
  const devices = useItemsOf(useDevices(), t`devices`);
  const { change: unsaved } = useUnsavedConfig()(device.id);
  const { change, error } = useConfigSwitch(device.id);
  const own = unsaved.character ?? device.config.character;
  const shown = characterOf(own);
  return (
    <>
      <XStack>
        {shown ? (
          <Character character={shown} state="online" size={previewSize} />
        ) : (
          <KindPicture device={device} />
        )}
      </XStack>
      <Problem>{error ? failureMessage(error) : undefined}</Problem>
      <RadioGroup
        label={t`Character`}
        selected={own}
        onSelect={(name: string) => change({ character: name })}
      >
        <XStack flexWrap="wrap" mx="$-0.5">
          {characters.map((character) => {
            const { name, label } = character;
            const wornBy = othersWith(name, device.id, devices);
            return (
              <Place key={name}>
                <RadioTile
                  value={name}
                  label={label}
                  detail={wornBy}
                  name={wornBy && t`${label}, also ${wornBy}`}
                >
                  <Character character={character} state="online" moves={name === own} />
                </RadioTile>
              </Place>
            );
          })}
          <Place>
            <RadioTile value={noCharacter} label={t`None`}>
              <KindPicture device={device} />
            </RadioTile>
          </Place>
        </XStack>
      </RadioGroup>
    </>
  );
}

export function CharacterSheet({ payload }: SheetProps<'character-sheet'>) {
  const { data: device } = useDevice(payload?.deviceId ?? '');
  return (
    <BottomSheet id={sheetId} title={t`Character`} subtitle={device?.displayName}>
      {device ? <CharacterChoices device={device} /> : null}
    </BottomSheet>
  );
}
