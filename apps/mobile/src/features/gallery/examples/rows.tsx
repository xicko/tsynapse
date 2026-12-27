import { Bell } from '@tamagui/lucide-icons';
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
  Row,
  RowButton,
  Section,
  shadow,
  SwipeAway,
  SwitchRow,
  Text,
} from '@tsynapse/ui';
import { Line, LinedRow } from '@tsynapse/ui/show/line';
import { View, XStack, YStack } from 'tamagui';

import { ActionLine } from '@/components/action-line';
import { Fact, Facts } from '@/components/facts';
import { explains } from '@/explained/explained-sheet';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { FileRow } from '@/features/files/file-row';

import type { Examples } from '../catalog';
import { InLine, nothingHappens, type ShownProps, State } from '../example';

function DeviceFacts({ data }: ShownProps) {
  return (
    <FactSection title={data.labels[0] ?? ''}>
      <FactRow label="Name" icon="rename" value={data.items[0]?.title} canCopy />
      <FactRow label="Address" icon="address" value={data.address} onChange={nothingHappens} />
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

const shadows = Object.entries(shadow);

function Shadows() {
  return (
    <InLine>
      {shadows.map(([name, boxShadow]) => (
        <State key={name} name={`shadow.${name}`}>
          <View width="$11" height="$9" m="$2" rounded="$4" bg="$raised" style={{ boxShadow }} />
        </State>
      ))}
    </InLine>
  );
}

function Rows({ data }: ShownProps) {
  const [first] = data.items;
  const shared = { title: first?.title ?? '', detail: first?.detail, onPress: nothingHappens };
  return (
    <YStack gap="$4">
      <State name="title, detail and picture">
        <Group>
          {data.items.map(({ key, title, detail }) => (
            <Row key={key} title={title} detail={detail} icon="computer" onPress={nothingHappens} />
          ))}
        </Group>
      </State>
      <State name="one line, dangerous, with a mark">
        <Group>
          <Row {...shared} titleLines={1} icon="computer" />
          <Row {...shared} danger icon="delete" />
          <Row {...shared} icon="info" trailing={<Badge tone="success">{data.line}</Badge>} />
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
              <SwitchRow value label="Quiet at a computer" icon="quiet" onChange={nothingHappens} />
              <BelowRow>
                <Text>{data.line}</Text>
              </BelowRow>
              <Row title="Backups" icon="choices" onPress={nothingHappens} />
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
    </Group>
  );
}

function Parts({ data }: ShownProps) {
  const items = data.items.slice(0, 5);
  return (
    <YStack>
      {items.map(({ key, title, detail }, index) => (
        <GroupPart key={key} first={index === 0} last={index === items.length - 1}>
          <Row title={title} detail={detail} icon="computer" onPress={nothingHappens} />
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

function Swiped({ data }: ShownProps) {
  const [first] = data.items;
  return (
    <Group>
      <SwipeAway label="Delete" onAway={nothingHappens}>
        <Row
          title={first?.title ?? ''}
          detail="Swipe on a phone"
          icon="phone"
          onPress={nothingHappens}
        />
      </SwipeAway>
    </Group>
  );
}

function LinesBetween({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      <Line />
      <Line tone="info" label={data.line} />
      <XStack gap="$3">
        <Text>Left</Text>
        <Line vertical tone="strong" />
        <Text>Right</Text>
      </XStack>
      <YStack>
        {data.labels.map((label, index) => (
          <LinedRow key={index}>
            <Bell size="$icon.standard" color="$textMuted" />
            <Text flex={1}>{label}</Text>
          </LinedRow>
        ))}
      </YStack>
    </YStack>
  );
}

const alwaysTitled = 'a row always has a title';

export const examples: Examples<'rows'> = {
  Row: {
    Shown: Rows,
    states: {
      disabled: ({ data }) => (
        <Group>
          <Row disabled title="Not now" detail={data.line} icon="lock" onPress={nothingHappens} />
        </Group>
      ),
      busy: ({ data }) => (
        <Group>
          <Row busy title="At work" detail={data.line} icon="refresh" onPress={nothingHappens} />
        </Group>
      ),
      error: ({ data }) => (
        <Group>
          <Row title="Wrong" problem={data.problem} icon="problem" onPress={nothingHappens} />
        </Group>
      ),
      empty: alwaysTitled,
    },
  },
  InfoRow: { Shown: WithPictures, states: 'only shows' },
  RowButton: {
    Shown: RowButtons,
    states: {
      disabled: () => (
        <Group>
          <RowButton disabled title="Not now" onPress={nothingHappens}>
            <Text flex={1}>Not now</Text>
          </RowButton>
        </Group>
      ),
      busy: () => (
        <Group>
          <RowButton busy title="At work" onPress={nothingHappens}>
            <Text flex={1}>At work</Text>
          </RowButton>
        </Group>
      ),
      error: 'what it holds says what is wrong',
      empty: alwaysTitled,
    },
  },
  GroupPart: { Shown: Parts, states: 'only shows' },
  Name: { Shown: Names, states: 'only shows' },
  Section: { Shown: Sections, states: 'only shows' },
  Card: { Shown: Cards, states: 'only shows' },
  Facts: { Shown: FactLines, states: 'only shows' },
  ActionLine: { Shown: Lines, states: 'only shows' },
  SwipeAway: {
    Shown: Swiped,
    states: {
      disabled: 'a row that has to stay is drawn without it',
      busy: 'the row is gone as soon as it is let go',
      error: 'a message says what failed',
      empty: 'it always holds a row',
    },
  },
  Line: { Shown: LinesBetween, states: 'only shows' },
  FactSection: {
    Shown: DeviceFacts,
    states: {
      disabled: 'a fact that cannot be changed is no button',
      busy: 'the sheet that changes a fact says so',
      error: 'the sheet that changes a fact says what is wrong',
      empty: () => (
        <FactSection title="Nothing known">
          <FactRow label="Address" icon="address" value={undefined} />
        </FactSection>
      ),
    },
  },
  FileRow: { Shown: Files, states: 'only shows' },
  Shadows: { Shown: Shadows, states: 'only shows' },
};
