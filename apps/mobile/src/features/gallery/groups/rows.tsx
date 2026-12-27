import { Folder, Inbox, Laptop, Send, Trash2 } from '@tamagui/lucide-icons';
import {
  Badge,
  BelowRow,
  Button,
  Card,
  Group,
  GroupPart,
  InfoRow,
  Name,
  oneOff,
  PageTabs,
  Row,
  RowButton,
  Section,
  SwipeAway,
  SwitchRow,
  Text,
} from '@tsynapse/ui';
import { useState } from 'react';
import { View, YStack } from 'tamagui';

import { ActionLine } from '@/components/action-line';
import { Fact, Facts } from '@/components/facts';
import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';
import { TileChoice } from '@/components/tile-choice';
import { explains } from '@/explained/explained-sheet';

import { nothingHappens, State, type ShownProps, type SpecimenGroup } from '../specimen';

function Rows({ data }: ShownProps) {
  const [first] = data.items;
  const shared = { title: first?.title ?? '', detail: first?.detail, onPress: nothingHappens };
  return (
    <YStack gap="$4">
      <State name="title, detail and picture">
        <Group>
          {data.items.map(({ key, title, detail }) => (
            <Row key={key} title={title} detail={detail} icon={Laptop} onPress={nothingHappens} />
          ))}
        </Group>
      </State>
      <State name="one line, busy, disabled, with a problem, dangerous, with a mark">
        <Group>
          <Row {...shared} titleLines={1} icon={Laptop} />
          <Row {...shared} busy icon={Laptop} />
          <Row {...shared} disabled icon={Laptop} />
          <Row {...shared} problem={data.problem} icon={Laptop} />
          <Row {...shared} danger icon={Trash2} />
          <Row {...shared} trailing={<Badge tone="success">{data.line}</Badge>} />
        </Group>
      </State>
    </YStack>
  );
}

const widthsOfPhones = [320, 375, 450].map((width) => ({
  width,
  group: oneOff(width - 32, 'a group on a phone of this width'),
}));

function WithPictures({ data }: ShownProps) {
  const [label = ''] = data.labels;
  return (
    <YStack gap="$4">
      {widthsOfPhones.map(({ width, group }) => (
        <State key={width} name={`on a phone ${width} wide`}>
          <View width={group} maxW="100%">
            <Group>
              <InfoRow title="Last backup" icon="backup" detail={data.line} />
              <InfoRow title={label} icon="computer" detail={data.line} problem={data.problem}>
                <Button look="outline" onPress={nothingHappens}>
                  Stop
                </Button>
              </InfoRow>
              <SwitchRow
                value
                label="Quiet while a computer is in use"
                icon="quiet"
                onChange={nothingHappens}
              />
              <BelowRow>
                <Text>{data.line}</Text>
              </BelowRow>
              <Row title="Backup choices" icon="choices" onPress={nothingHappens} />
            </Group>
          </View>
        </State>
      ))}
    </YStack>
  );
}

function Names({ data }: ShownProps) {
  return (
    <YStack gap="$2">
      {data.items.slice(0, 12).map(({ key, title }) => (
        <Name key={key} lines={1}>
          {title}
        </Name>
      ))}
    </YStack>
  );
}

function RowButtons({ data }: ShownProps) {
  const [first] = data.items;
  const title = first?.title ?? '';
  return (
    <Group>
      <RowButton title={title} onPress={nothingHappens}>
        <Text flex={1}>{data.line}</Text>
      </RowButton>
      <RowButton title={title} shown onPress={nothingHappens}>
        <Text flex={1}>Shown beside the list</Text>
      </RowButton>
      <RowButton title={title} chosen onPress={nothingHappens}>
        <Text flex={1}>Chosen</Text>
      </RowButton>
      <RowButton title={title} busy onPress={nothingHappens}>
        <Text flex={1}>Busy</Text>
      </RowButton>
      <RowButton title={title} disabled onPress={nothingHappens}>
        <Text flex={1}>Disabled</Text>
      </RowButton>
    </Group>
  );
}

function Parts({ data }: ShownProps) {
  const items = data.items.slice(0, 5);
  return (
    <YStack>
      {items.map(({ key, title, detail }, index) => (
        <GroupPart key={key} first={index === 0} last={index === items.length - 1}>
          <Row title={title} detail={detail} onPress={nothingHappens} />
        </GroupPart>
      ))}
    </YStack>
  );
}

function Cards({ data }: ShownProps) {
  return (
    <YStack gap="$3">
      <Card>
        <Text fontWeight="600">{data.line}</Text>
        <Text color="$textMuted">{data.text}</Text>
      </Card>
      <Card>
        <Text>{data.address}</Text>
      </Card>
    </YStack>
  );
}

function FactLines({ data }: ShownProps) {
  return (
    <Facts>
      <Fact label="Name" icon="computer">
        {data.items[0]?.title}
      </Fact>
      <Fact label="Command" icon="shell" code>
        {data.address}
      </Fact>
      <Fact label="About" icon="read">
        {data.text}
      </Fact>
    </Facts>
  );
}

function Sections({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      {data.labels.slice(0, 3).map((label, index) => (
        <Section
          key={index}
          label={label}
          onInfo={index === 0 ? explains('connection') : undefined}
        >
          <Card>
            <Text>{data.line}</Text>
          </Card>
        </Section>
      ))}
    </YStack>
  );
}

function Lines({ data }: ShownProps) {
  const [label = '', other] = data.labels;
  return (
    <YStack gap="$4">
      <ActionLine title={data.line} detail={data.text}>
        <Button onPress={nothingHappens}>{label}</Button>
      </ActionLine>
      <ActionLine title={data.address} detail={data.problem}>
        <Button look="outline" onPress={nothingHappens}>
          {other ?? label}
        </Button>
        <Button onPress={nothingHappens}>{label}</Button>
      </ActionLine>
    </YStack>
  );
}

const tabIcons = [Folder, Inbox, Send] as const;

function Tabs({ data }: ShownProps) {
  const [chosen, setChosen] = useState('0');
  const tabs = data.labels.map((label, index) => ({
    name: String(index),
    label,
    icon: tabIcons[index % tabIcons.length] ?? Folder,
    count: index === 1 ? data.count : 0,
  }));
  return (
    <View height="$12">
      <PageTabs label="Examples" tabs={tabs} selected={chosen} onSelect={setChosen}>
        <Text p="$4">{tabs.find(({ name }) => name === chosen)?.label}</Text>
      </PageTabs>
    </View>
  );
}

function Swiped({ data }: ShownProps) {
  const [first] = data.items;
  return (
    <Group>
      <SwipeAway label="Delete" onAway={nothingHappens}>
        <Row title={first?.title ?? ''} detail="Swipe on a phone" onPress={nothingHappens} />
      </SwipeAway>
    </Group>
  );
}

function Column({ data }: ShownProps) {
  return (
    <PageColumn kind="controls" bg="$field" py="$3">
      <Text>{data.text}</Text>
    </PageColumn>
  );
}

function Giving({ data }: ShownProps) {
  return (
    <YStack maxH="$12" borderWidth="$line.hairline" borderColor="$borderColor">
      <GivingWay>
        <Text>{data.text}</Text>
      </GivingWay>
      <Text p="$2">This line stays when there is little room.</Text>
    </YStack>
  );
}

const noTile = {
  chosen: () => null,
  choose: () => Promise.resolve('there' as const),
};

function TileChoices({ data }: ShownProps) {
  const [first] = data.items;
  return (
    <Group>
      <TileChoice
        tiles={noTile}
        tileName={first?.title ?? ''}
        id="example"
        name={first?.title ?? ''}
        does={data.line}
        offers={data.text}
      />
    </Group>
  );
}

export const rows: SpecimenGroup = {
  title: 'Rows and cards',
  specimens: [
    { name: 'Row', also: ['Group'], Shown: Rows },
    {
      name: 'InfoRow',
      also: ['BelowRow', 'RowPicture', 'RoomForPictures'],
      Shown: WithPictures,
    },
    { name: 'Name', Shown: Names },
    { name: 'RowButton', Shown: RowButtons },
    { name: 'GroupPart', Shown: Parts },
    { name: 'Card', Shown: Cards },
    { name: 'Facts', also: ['Fact'], Shown: FactLines },
    { name: 'Section', also: ['WithInfo'], Shown: Sections },
    { name: 'ActionLine', Shown: Lines },
    { name: 'TileChoice', Shown: TileChoices },
    { name: 'PageTabs', Shown: Tabs },
    { name: 'SwipeAway', Shown: Swiped },
    { name: 'PageColumn', Shown: Column },
    { name: 'GivingWay', Shown: Giving },
  ],
};
