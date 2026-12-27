import type { Device } from '@tsynapse/api';
import { BottomSheet, Problem, useShowsDialogs } from '@tsynapse/ui';
import { RadioGroup } from '@tsynapse/ui/choices/radio';
import { RadioTile } from '@tsynapse/ui/choices/radio-tile';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import type { ReactNode } from 'react';
import { Text, View, XStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { failureMessage } from '@/hub/failure';
import { openSheet } from '@/sheets/open-sheet';

import { useConfigSwitch, useUnsavedConfig } from '../device-config';
import { KindPicture } from '../device-mark';
import { useDevice, useDevices } from '../devices-queries';

import { Character } from './character';
import { characterOf, characters, noCharacter } from './characters';

const sheetId = 'character-sheet';
const previewSize = 96;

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
    <SheetScroll>
      <XStack items="center" gap="$3">
        {shown ? (
          <Character character={shown} state="online" size={previewSize} />
        ) : (
          <KindPicture device={device} />
        )}
        <Text flex={1} fontSize="$2" color="$textMuted">
          It walks while agents work on the device, hops when one has finished, and sleeps while the
          device is offline.
        </Text>
      </XStack>
      <Problem>{error ? failureMessage(error) : undefined}</Problem>
      <RadioGroup
        label="Character"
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
                  name={wornBy && `${label}, also ${wornBy}`}
                >
                  <Character character={character} state="online" moves={name === own} />
                </RadioTile>
              </Place>
            );
          })}
          <Place>
            <RadioTile value={noCharacter} label="None">
              <KindPicture device={device} />
            </RadioTile>
          </Place>
        </XStack>
      </RadioGroup>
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
