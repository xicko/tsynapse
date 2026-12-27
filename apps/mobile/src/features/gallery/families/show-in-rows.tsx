import { plural } from '@lingui/core/macro';
import { Folder } from '@tamagui/lucide-icons';
import { Card, Row, Text } from '@tsynapse/ui';
import { Accordion } from '@tsynapse/ui/show/accordion';
import { FirstRows } from '@tsynapse/ui/show/first-rows';
import { Fold, FoldArrow, FoldHead } from '@tsynapse/ui/show/fold';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { LoadingShape, Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonCard } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonGroup, SkeletonRows } from '@tsynapse/ui/show/skeleton-rows';
import { useState } from 'react';
import { XStack, YStack } from 'tamagui';

import type { MockData } from '../mock-data';
import { InLine, nothingHappens, type ShownProps, type SpecimenOfFamily } from '../specimen';

const mostParts = 12;
const belowTheName = 6;

export const skeleton: SpecimenOfFamily = {
  name: 'Skeleton',
  also: ['SkeletonText', 'LoadingShape'],
  Shown: () => (
    <LoadingShape label="Loading a card">
      <Card>
        <XStack gap="$3" items="center">
          <Skeleton width="$7" height="$7" rounded="$round" />
          <YStack flex={1}>
            <SkeletonText size="$4" />
            <SkeletonText size="$2" lines={2} at={1} />
          </YStack>
        </XStack>
      </Card>
    </LoadingShape>
  ),
  states: 'only shows',
};

export const skeletonRows: SpecimenOfFamily = {
  name: 'SkeletonRows',
  also: ['SkeletonGroup', 'SkeletonHeading', 'SkeletonRow'],
  Shown: () => (
    <YStack gap="$3">
      <SkeletonRows icon label="Loading devices" rows={3} />
      <SkeletonRows icon={36} label="Loading notes" rows={2} detail={false} />
      <LoadingShape label="Loading apps">
        <SkeletonGroup heading icon detail={3} end={48} rows={2} />
      </LoadingShape>
    </YStack>
  ),
  states: 'only shows',
};

export const skeletonCard: SpecimenOfFamily = {
  name: 'SkeletonCard',
  also: ['SkeletonButton'],
  Shown: () => (
    <LoadingShape label="Loading todos">
      <SkeletonCard lines={['$4', '$2', '$2']} buttons={2} />
    </LoadingShape>
  ),
  states: 'only shows',
};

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
      </InLine>
    </YStack>
  );
}

export const fold: SpecimenOfFamily = {
  name: 'Fold',
  also: ['FoldHead', 'FoldArrow'],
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
};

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

export const accordion: SpecimenOfFamily = {
  name: 'Accordion',
  Shown: ({ data }) => <Accordion level={belowTheName} parts={partsOf(data)} startsOpen={['0']} />,
  states: {
    disabled: () => <Accordion several level={belowTheName} parts={oneIsOff} />,
    busy: 'what is inside says that it loads',
    error: 'what is inside says what is wrong',
    empty: 'a page without parts shows its own words',
  },
};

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
    </YStack>
  );
}

export const showMore: SpecimenOfFamily = {
  name: 'ShowMore',
  Shown: ShowMores,
  states: {
    disabled: () => <ShowMore disabled more={12} onPress={nothingHappens} />,
    busy: () => <ShowMore busy more={12} onPress={nothingHappens} />,
    error: 'the list says why more did not come',
    empty: 'without more it is not there',
  },
};

const rowsAtFirst = 2;

export const firstRows: SpecimenOfFamily = {
  name: 'FirstRows',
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
};
