import { Bell, Laptop } from '@tamagui/lucide-icons';
import { scale } from '@tsynapse/ui';
import { Avatar } from '@tsynapse/ui/show/avatar';
import { Keys } from '@tsynapse/ui/show/keys';
import { Line, LinedRow } from '@tsynapse/ui/show/line';
import { Link } from '@tsynapse/ui/show/link';
import { ProgressRing } from '@tsynapse/ui/show/progress-ring';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { Text, XStack, YStack } from 'tamagui';

import { InLine, nothingHappens, type ShownProps, type SpecimenOfFamily } from '../specimen';

const mostAvatars = 12;
const whole = 100;

function Avatars({ data }: ShownProps) {
  return (
    <InLine>
      <Avatar size="large" name={data.address} picture={data.picture} />
      {data.items.slice(0, mostAvatars).map(({ key, title }) => (
        <Avatar key={key} name={title} />
      ))}
      <Avatar square name="App" label="The app" />
      <Avatar square name="Laptop" icon={<Laptop size="$icon.large" color="$color" />} />
      <Avatar size="small" name="Small one" />
    </InLine>
  );
}

function BusyAvatar({ data }: ShownProps) {
  return <Avatar name={data.address} picture="data:image/png;base64,AAAA" />;
}

export const avatar: SpecimenOfFamily = {
  name: 'Avatar',
  Shown: Avatars,
  states: {
    disabled: 'it only shows',
    busy: BusyAvatar,
    error: BusyAvatar,
    empty: () => <Avatar name="" />,
  },
};

function Lines({ data }: ShownProps) {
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

export const line: SpecimenOfFamily = {
  name: 'Line',
  also: ['LinedRow'],
  Shown: Lines,
  states: 'only shows',
};

export const waiting: SpecimenOfFamily = {
  name: 'Waiting',
  Shown: ({ data }) => (
    <YStack gap="$3">
      <Waiting label={data.line} />
      <Waiting wordless label="Waiting without words" />
      <Waiting atOnce label="Seen at once" />
    </YStack>
  ),
  states: 'only shows',
};

function Rings({ data }: ShownProps) {
  const percent = data.share * whole;
  return (
    <InLine>
      <ProgressRing size={scale.icon.large} percent={percent} label="Small" />
      <ProgressRing percent={percent} label="Usual" tone="success" />
      <ProgressRing size={scale.size[9]} percent={percent} label="With a number">
        <Text fontSize="$2" fontWeight="600">
          {`${Math.min(whole, Math.round(percent))} %`}
        </Text>
      </ProgressRing>
    </InLine>
  );
}

export const progressRing: SpecimenOfFamily = {
  name: 'ProgressRing',
  Shown: Rings,
  states: {
    disabled: 'it only shows',
    busy: () => <ProgressRing percent={undefined} label="Without a known end" />,
    error: () => <ProgressRing percent={whole} tone="danger" label="Stopped" />,
    empty: () => <ProgressRing percent={0} label="Not begun" />,
  },
};

const wayToSearch = [['Ctrl', 'K']];
const manyWays = [['⌘', '⇧', 'P'], ['/'], ['Shift', 'F10']];

export const keys: SpecimenOfFamily = {
  name: 'Keys',
  Shown: () => (
    <InLine>
      <Keys ways={wayToSearch} />
      <Keys ways={manyWays} />
    </InLine>
  ),
  states: 'only shows',
};

const page = 'https://example.com/help';

function Links({ data }: ShownProps) {
  return (
    <YStack gap="$2">
      <Link to={page}>{data.line}</Link>
      <Link external to={page}>
        {data.address}
      </Link>
      <Link onPress={nothingHappens}>Without an address</Link>
      <Text>
        {'In the middle of '}
        <Link inText to={page}>
          {data.line}
        </Link>
        {' and further words.'}
      </Text>
    </YStack>
  );
}

export const link: SpecimenOfFamily = {
  name: 'Link',
  Shown: Links,
  states: {
    disabled: () => (
      <Link disabled to={page}>
        Not now
      </Link>
    ),
    busy: () => (
      <Link busy to={page}>
        Being opened
      </Link>
    ),
    error: 'a message says when a page did not open',
    empty: () => <Link to={page}>{''}</Link>,
  },
};
