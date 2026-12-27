import { File } from '@tamagui/lucide-icons';
import { scale, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { CardButton } from '@/features/agents/card-button';
import { MultilineField } from '@/features/agents/multiline-field';
import { Character } from '@/features/devices/characters/character';
import { characters } from '@/features/devices/characters/characters';
import { CopyButton, CopyRow } from '@/features/devices/copy-button';
import { OnlineBadge } from '@/features/devices/device-badges';
import { DeviceMark } from '@/features/devices/device-mark';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { FileBadge, IconBadge } from '@/features/files/file-badge';
import { FileRow } from '@/features/files/file-row';
import { AppIcon } from '@/features/notifications/app-icon';
import { KeyButton, ModifierButton } from '@/features/terminals/key-bar/key-button';

import { deviceWith } from '../mock-parts';
import { InLine, nothingHappens, State, type ShownProps, type SpecimenGroup } from '../specimen';

const systems = ['windows', 'macOS', 'linux', 'android', 'iOS'];
const nights = [0, 1, 2, 3, 4].map((second) => `2026-12-27T10:00:0${second}Z`);
const characterStates = ['online', 'working', 'offline', 'glad', 'waking'] as const;
const holds = ['off', 'once', 'locked'] as const;

function DeviceFacts({ data }: ShownProps) {
  return (
    <FactSection title={data.labels[0] ?? ''}>
      <FactRow label="Name" value={data.items[0]?.title} canCopy />
      <FactRow label="Address" value={data.address} onChange={nothingHappens} />
      <FactRow label="Nothing known" value={undefined} />
    </FactSection>
  );
}

function Files({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      {data.items.slice(0, 6).map(({ key, title, detail = '' }) => (
        <FileRow key={key} name={title} detail={detail} mediaType="application/pdf" />
      ))}
    </YStack>
  );
}

function FileBadges({ data }: ShownProps) {
  return (
    <InLine>
      <FileBadge name="report.pdf" mediaType="application/pdf" />
      <FileBadge name="picture.png" mediaType="image/png" picture={data.picture} />
      <FileBadge name="film.mp4" mediaType="video/mp4" />
      <FileBadge name="unknown" />
      <IconBadge icon={File} />
    </InLine>
  );
}

function AppIcons({ data }: ShownProps) {
  return (
    <InLine>
      {data.items.slice(0, 8).map(({ key, title }) => (
        <AppIcon key={key} name={title} url={undefined} />
      ))}
      <AppIcon name="With a picture" url={data.picture} />
    </InLine>
  );
}

function Characters() {
  return (
    <InLine>
      {characters.slice(0, 6).map((character, index) => (
        <Character
          key={character.name}
          character={character}
          state={characterStates[index % characterStates.length] ?? 'online'}
        />
      ))}
      {characters.slice(6, 12).map((character, index) => (
        <Character
          key={character.name}
          character={character}
          state={characterStates[index % characterStates.length] ?? 'online'}
          small={index < 3 ? 'row' : 'line'}
        />
      ))}
      {characters
        .slice(0, 1)
        .flatMap((character) =>
          nights.map((night) => (
            <Character key={night} character={character} state="offline" asleepSince={night} />
          )),
        )}
    </InLine>
  );
}

function DeviceMarks({ data }: ShownProps) {
  const name = data.items[0]?.title ?? '';
  return (
    <InLine>
      {systems.map((os) => (
        <DeviceMark key={os} device={deviceWith(name, os)} />
      ))}
      <DeviceMark device={deviceWith(name, 'linux', false)} />
    </InLine>
  );
}

function OnlineBadges() {
  return (
    <InLine>
      <OnlineBadge online />
      <OnlineBadge online isInUse />
      <OnlineBadge online={false} />
    </InLine>
  );
}

function CardButtons({ data }: ShownProps) {
  const label = data.items[0]?.title ?? '';
  return (
    <YStack gap="$3">
      <CardButton label={label} onPress={nothingHappens}>
        <Text>{data.line}</Text>
      </CardButton>
      <CardButton label={label} urgent onPress={nothingHappens}>
        <Text>Urgent</Text>
      </CardButton>
      <CardButton label={label} shown onPress={nothingHappens}>
        <Text>Shown beside the list</Text>
      </CardButton>
      <CardButton label={label} onPress={undefined}>
        <Text>Cannot be pressed</Text>
      </CardButton>
    </YStack>
  );
}

function SmallButtons({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      <State name="CopyButton">
        <InLine>
          <CopyButton label="Copy" text={data.line} />
          <CopyButton label="Copy" text={data.line} iconOnly />
        </InLine>
        <CopyRow label={data.labels[0] ?? ''} text={data.line} />
      </State>
      <State name="KeyButton and ModifierButton">
        <InLine>
          <KeyButton label="Escape" caption="Esc" onPress={nothingHappens} />
          {holds.map((hold) => (
            <ModifierButton
              key={hold}
              label="Control"
              caption="Ctrl"
              hold={hold}
              onPress={nothingHappens}
            />
          ))}
        </InLine>
      </State>
    </YStack>
  );
}

function LongFields({ data }: ShownProps) {
  const [text, setText] = useState(data.text);
  const shared = { minH: scale.size[11], tallest: 200, onChangeText: setText };
  return (
    <YStack gap="$4">
      <MultilineField {...shared} label={data.labels[0] ?? ''} hint={data.line} value={text} />
      <MultilineField {...shared} label="Wrong" error={data.problem} value="" />
    </YStack>
  );
}

export const facts: SpecimenGroup = {
  title: 'Facts, files and small buttons',
  specimens: [
    { name: 'FactSection', also: ['FactRow'], of: 'devices', Shown: DeviceFacts },
    { name: 'FileRow', of: 'files', Shown: Files },
    { name: 'FileBadge', also: ['IconBadge'], of: 'files', Shown: FileBadges },
    { name: 'AppIcon', of: 'notifications', Shown: AppIcons },
    { name: 'Character', of: 'devices', Shown: Characters },
    { name: 'DeviceMark', of: 'devices', Shown: DeviceMarks },
    { name: 'OnlineBadge', of: 'devices', Shown: OnlineBadges },
    { name: 'CardButton', of: 'agents', Shown: CardButtons },
    { name: 'Small buttons', of: 'devices and terminals', Shown: SmallButtons },
    { name: 'MultilineField', of: 'agents', Shown: LongFields },
  ],
};
