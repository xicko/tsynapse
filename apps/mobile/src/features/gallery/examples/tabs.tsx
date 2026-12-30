import { plural } from '@lingui/core/macro';
import { Folder, Inbox, Send } from '@tamagui/lucide-icons';
import { Button, PageTabs, Row, showToast, Text } from '@tsynapse/ui';
import { Breadcrumb } from '@tsynapse/ui/content/breadcrumb';
import { Carousel } from '@tsynapse/ui/content/carousel';
import { PageDots } from '@tsynapse/ui/content/page-dots';
import { Pagination } from '@tsynapse/ui/content/pagination';
import { Accordion } from '@tsynapse/ui/show/accordion';
import { FirstRows } from '@tsynapse/ui/show/first-rows';
import { Fold, FoldArrow, FoldHead } from '@tsynapse/ui/show/fold';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';
import { View, YStack } from 'tamagui';

import { GivingWay } from '@/components/giving-way';
import { PageColumn } from '@/components/page-column';

import type { Examples } from '../catalog';
import { InLine, nothingHappens, type ShownProps } from '../example';
import type { MockData, MockItem } from '../mock-data';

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

const say = (title: string) => () => showToast({ title: `${title} was pressed` });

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

const pagesFrom = (count: number) => Math.ceil(count / 10);

function Paginations({ data }: ShownProps) {
  const [page, setPage] = useState(3);
  const pages = pagesFrom(data.count) + 5;
  return <Pagination label="Pages of the list" page={page} pages={pages} onChange={setPage} />;
}

const DisabledPagination = () => (
  <Pagination disabled label="Pages for later" page={2} pages={4} onChange={nothingHappens} />
);

const BusyPagination = () => (
  <Pagination busy label="Pages that load" page={2} pages={4} onChange={nothingHappens} />
);

const mostParts = 12;

const belowTheName = 3;

function Folds({ data }: ShownProps) {
  const [open, setOpen] = useState(true);
  return (
    <YStack gap="$2">
      <Fold startsOpen head={data.line}>
        <Text>{data.text}</Text>
      </Fold>
      <FoldHead open={open} name={`Details of ${data.address}`} onToggle={setOpen}>
        <Text numberOfLines={1} fontWeight="600">
          {data.address}
        </Text>
      </FoldHead>
      <InLine>
        <FoldArrow open={open} />
        <FoldArrow open={!open} />
        <FoldArrow beside open={open} />
        <FoldArrow beside open={!open} />
      </InLine>
    </YStack>
  );
}

const partsOf = ({ items, text }: MockData) =>
  items.slice(0, mostParts).map(({ key, title, detail }) => ({
    value: key,
    title,
    detail,
    icon: <Folder size="$icon.standard" color="$textMuted" />,
    children: text,
  }));

const oneIsOff = [
  { value: 'on', title: 'It opens', children: 'Here it is.' },
  { value: 'off', title: 'It does not open', disabled: true, children: 'Never seen.' },
];

const showLines = (lines: number) =>
  plural(lines, { one: 'Show # more line', other: 'Show # more lines' });

function ShowMores({ data }: ShownProps) {
  const [open, setOpen] = useState(false);
  return (
    <YStack gap="$2">
      <ShowMore
        more={data.count}
        inWords={showLines}
        open={open}
        of={data.address}
        onPress={() => setOpen(!open)}
      />
      <ShowMore more={data.count} step={10} onPress={nothingHappens} />
      <ShowMore onPress={nothingHappens} />
      <ShowMore quiet more={data.count} onPress={nothingHappens} />
    </YStack>
  );
}

const rowsAtFirst = 2;

export const examples: Examples<'tabs'> = {
  PageTabs: {
    Shown: Tabs,
    states: {
      disabled: 'a tab that cannot be opened is not there',
      busy: 'the page below it says that it loads',
      error: 'the page below it says what is wrong',
      empty: 'a page without parts has no tabs',
    },
  },
  Breadcrumb: {
    Shown: Breadcrumbs,
    states: {
      disabled: 'a page above is always open',
      busy: 'it has the names from its page and loads nothing',
      error: 'it has the names from its page and loads nothing',
      empty: BreadcrumbOfTheFirst,
    },
  },
  Pagination: {
    Shown: Paginations,
    states: {
      disabled: DisabledPagination,
      busy: BusyPagination,
      error: 'the list beside it says what failed',
      empty: 'with one page there is nothing to choose, and it draws nothing',
    },
  },
  PageDots: {
    Shown: Dots,
    states: {
      disabled: 'what it turns can always be turned',
      busy: waits,
      error: waits,
      empty: 'with one page there is nothing to choose, and it draws nothing',
    },
  },
  Carousel: {
    Shown: Carousels,
    states: {
      disabled: 'a slide can always be reached, and what is on it can be off',
      busy: waits,
      error: waits,
      empty: 'without slides it draws nothing, and its page says why',
    },
  },
  Accordion: {
    Shown: ({ data }) => (
      <Accordion level={belowTheName} parts={partsOf(data)} startsOpen={['0']} />
    ),
    states: {
      disabled: () => <Accordion several level={belowTheName} parts={oneIsOff} />,
      busy: 'what is inside says that it loads',
      error: 'what is inside says what is wrong',
      empty: 'a page without parts shows its own words',
    },
  },
  Fold: {
    Shown: Folds,
    states: {
      disabled: () => (
        <Fold disabled head="Nothing to open yet">
          {null}
        </Fold>
      ),
      busy: 'what is inside says that it loads',
      error: 'what is inside says what is wrong',
      empty: 'without content it is off, or it is not there',
    },
  },
  ShowMore: {
    Shown: ShowMores,
    states: {
      disabled: () => <ShowMore disabled more={12} onPress={nothingHappens} />,
      busy: () => <ShowMore busy more={12} onPress={nothingHappens} />,
      error: 'the list says why more did not come',
      empty: 'without more it is not there',
    },
  },
  FirstRows: {
    Shown: ({ data }) => (
      <FirstRows items={data.items} few={rowsAtFirst}>
        {({ key, title, detail }) => (
          <Row key={key} title={title} detail={detail} icon="folder" onPress={nothingHappens} />
        )}
      </FirstRows>
    ),
    states: {
      disabled: 'each row says it for itself',
      busy: 'each row says it for itself',
      error: 'the list says why more did not come',
      empty: 'the page says that there is nothing',
    },
  },
  PageColumn: { Shown: Column, states: 'only shows' },
  GivingWay: { Shown: Giving, states: 'only shows' },
};
