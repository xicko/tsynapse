import { Copy, Pencil, Save, Trash2 } from '@tamagui/lucide-icons';
import { Button, IconButton, showToast, Text } from '@tsynapse/ui';
import { Breadcrumb } from '@tsynapse/ui/content/breadcrumb';
import { ButtonGroup } from '@tsynapse/ui/content/button-group';
import { Carousel } from '@tsynapse/ui/content/carousel';
import { PageDots } from '@tsynapse/ui/content/page-dots';
import { SplitButton } from '@tsynapse/ui/content/split-button';
import { Toolbar } from '@tsynapse/ui/content/toolbar';
import { useState } from 'react';
import { YStack } from 'tamagui';

import type { MockItem } from '../mock-data';
import { nothingHappens, type Family, type ShownProps } from '../specimen';

const say = (title: string) => () => showToast({ title: `${title} was pressed` });

function Groups({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      <ButtonGroup label="Change the note">
        <Button icon={Pencil} onPress={say('Edit')}>
          Edit
        </Button>
        <Button icon={Copy} onPress={say('Copy')}>
          Copy
        </Button>
        <Button icon={Trash2} aria-label="Delete the note" onPress={say('Delete')} />
      </ButtonGroup>
      <ButtonGroup label="With these names">
        {data.labels.slice(0, 4).map((label, index) => (
          <Button key={index} onPress={say(label)}>
            {label}
          </Button>
        ))}
      </ButtonGroup>
    </YStack>
  );
}

const DisabledGroup = () => (
  <ButtonGroup label="Not now">
    <Button disabled>Edit</Button>
    <Button disabled>Copy</Button>
  </ButtonGroup>
);

const BusyGroup = () => (
  <ButtonGroup label="One of them works">
    <Button busy>Edit</Button>
    <Button onPress={nothingHappens}>Copy</Button>
  </ButtonGroup>
);

const otherWays = [
  { name: 'copy', label: 'Save a copy', icon: Copy, run: say('Save a copy') },
  { name: 'later', label: 'Save later', run: say('Save later') },
  { name: 'away', label: 'Throw away', icon: Trash2, danger: true, run: say('Throw away') },
];

function SplitButtons({ data }: ShownProps) {
  const [first = ''] = data.labels;
  return (
    <YStack gap="$4">
      <SplitButton
        look="primary"
        icon={Save}
        more="Other ways to save"
        items={otherWays}
        onPress={say('Save')}
      >
        Save
      </SplitButton>
      <SplitButton more="Other ways" items={otherWays} onPress={say(first)}>
        {first}
      </SplitButton>
    </YStack>
  );
}

const DisabledSplitButton = () => (
  <SplitButton disabled more="Other ways, not now" items={otherWays} onPress={nothingHappens}>
    Save
  </SplitButton>
);

const BusySplitButton = () => (
  <SplitButton busy more="Other ways, soon" items={otherWays} onPress={nothingHappens}>
    Save
  </SplitButton>
);

const SplitButtonWithoutMore = () => (
  <SplitButton more="No other way" items={[]} onPress={nothingHappens}>
    Save
  </SplitButton>
);

const Toolbars = ({ data }: ShownProps) => (
  <YStack gap="$4">
    <Toolbar label="Change the picture">
      <IconButton label="Edit the picture" icon={Pencil} onPress={say('Edit')} />
      <IconButton label="Copy the picture" icon={Copy} onPress={say('Copy')} />
      <IconButton label="Delete the picture" icon={Trash2} onPress={say('Delete')} />
    </Toolbar>
    <Toolbar label="Buttons with these names" flexWrap="wrap">
      {data.labels.slice(0, 4).map((label, index) => (
        <Button key={index} look="outline" onPress={say(label)}>
          {label}
        </Button>
      ))}
    </Toolbar>
  </YStack>
);

const DisabledToolbar = () => (
  <Toolbar label="Nothing can be done now">
    <IconButton disabled label="Edit, not now" icon={Pencil} />
    <IconButton disabled label="Copy, not now" icon={Copy} />
  </Toolbar>
);

const BusyToolbar = () => (
  <Toolbar label="One button works">
    <IconButton busy label="Being saved" icon={Save} />
    <IconButton label="Copy meanwhile" icon={Copy} onPress={nothingHappens} />
  </Toolbar>
);

const stepsFrom = (items: readonly MockItem[]) =>
  items.map(({ key, title }) => ({ key, name: title, onPress: say(title) }));

function Breadcrumbs({ data }: ShownProps) {
  return (
    <YStack gap="$4">
      <Breadcrumb steps={stepsFrom(data.items.slice(0, 2))} here={data.line} />
      <Breadcrumb
        label="A long way"
        steps={stepsFrom(data.items.slice(0, 12))}
        here={data.labels[0] ?? ''}
      />
    </YStack>
  );
}

const BreadcrumbOfTheFirst = () => <Breadcrumb label="The first page" steps={[]} here="Notes" />;

function Dots({ data }: ShownProps) {
  const [few, setFew] = useState(2);
  const [many, setMany] = useState(1);
  return (
    <YStack gap="$2" items="center">
      <PageDots label="Few pictures" page={few} pages={5} onChange={setFew} />
      <PageDots label="All pictures" page={many} pages={data.count + 7} onChange={setMany} />
    </YStack>
  );
}

function Slide({ title, detail }: Omit<MockItem, 'key'>) {
  return (
    <YStack gap="$2" p="$4" mx="$1" minH="$12" rounded="$4" bg="$surface">
      <Text fontWeight="600">{title}</Text>
      <Text color="$textMuted">{detail}</Text>
      <Button self="flex-start" onPress={say(title)}>
        Open
      </Button>
    </YStack>
  );
}

const keyOf = ({ key }: MockItem) => key;
const showSlide = ({ key, ...item }: MockItem) => <Slide key={key} {...item} />;

function Carousels({ data }: ShownProps) {
  return (
    <YStack gap="$5">
      <Carousel label="Computers one by one" items={data.items} keyOf={keyOf} show={showSlide} />
      <Carousel label="Only one" items={data.items.slice(0, 1)} keyOf={keyOf} show={showSlide} />
    </YStack>
  );
}

const waits = 'what waits or failed is said by the slide itself';

export const contentParts: Family['specimens'] = [
  {
    name: 'ButtonGroup',
    Shown: Groups,
    states: {
      disabled: DisabledGroup,
      busy: BusyGroup,
      error: 'what failed is said beside the group, as with every button',
      empty: 'a group without buttons is not drawn by its page',
    },
  },
  {
    name: 'SplitButton',
    Shown: SplitButtons,
    states: {
      disabled: DisabledSplitButton,
      busy: BusySplitButton,
      error: 'what failed is said beside the button, as with every button',
      empty: SplitButtonWithoutMore,
    },
  },
  {
    name: 'Toolbar',
    Shown: Toolbars,
    states: {
      disabled: DisabledToolbar,
      busy: BusyToolbar,
      error: 'what failed is said beside the bar, as with every button',
      empty: 'a bar without buttons is not drawn by its page',
    },
  },
  {
    name: 'Breadcrumb',
    Shown: Breadcrumbs,
    states: {
      disabled: 'a page above is always open',
      busy: 'it has the names from its page and loads nothing',
      error: 'it has the names from its page and loads nothing',
      empty: BreadcrumbOfTheFirst,
    },
  },
  {
    name: 'PageDots',
    Shown: Dots,
    states: {
      disabled: 'what it turns can always be turned',
      busy: waits,
      error: waits,
      empty: 'with one page there is nothing to choose, and it draws nothing',
    },
  },
  {
    name: 'Carousel',
    Shown: Carousels,
    states: {
      disabled: 'a slide can always be reached, and what is on it can be off',
      busy: waits,
      error: waits,
      empty: 'without slides it draws nothing, and its page says why',
    },
  },
];
