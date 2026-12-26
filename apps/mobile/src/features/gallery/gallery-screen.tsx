import { useLocalSearchParams } from 'expo-router';
import { memo, useState } from 'react';
import { useColorScheme } from 'react-native';
import { H4, ScrollView, Text, Theme, YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { themeChoices, type ThemeChoice } from '@/theme/theme-store';

import { GalleryBar } from './gallery-bar';
import { amounts, dataFor, type Amount } from './mock-data';
import type { Specimen, SpecimenGroup } from './specimen';
import { specimenGroups } from './specimen-groups';

type WithAmount = { readonly amount: Amount };

const Shelf = memo(function Shelf({ specimen, amount }: WithAmount & { specimen: Specimen }) {
  const { name, also = [], Shown } = specimen;
  return (
    <YStack gap="$3" testID={`specimen-${name}`}>
      <YStack>
        <Text role="heading" fontSize="$4" fontWeight="600">
          {name}
        </Text>
        {also.length > 0 ? (
          <Text fontSize="$1" color="$textMuted">
            {`with ${also.join(', ')}`}
          </Text>
        ) : null}
      </YStack>
      <Shown key={amount} data={dataFor(amount)} />
    </YStack>
  );
});

function Shelves({ group, amount }: WithAmount & { readonly group: SpecimenGroup }) {
  return (
    <YStack gap="$5">
      <H4>{group.title}</H4>
      {group.specimens.map((specimen) => (
        <Shelf key={specimen.name} specimen={specimen} amount={amount} />
      ))}
    </YStack>
  );
}

export function GalleryScreen() {
  const address = useLocalSearchParams();
  const system = useColorScheme() === 'light' ? 'light' : 'dark';
  const [amount, setAmount] = useState<Amount>(
    () => amounts.find((one) => one === textIn(address, 'data')) ?? 'usual',
  );
  const [choice, setChoice] = useState<ThemeChoice>(
    () => themeChoices.find((one) => one === textIn(address, 'theme')) ?? 'system',
  );
  useKeepInAddress({ data: amount, theme: choice });
  return (
    <Theme name={choice === 'system' ? system : choice}>
      <YStack flex={1} bg="$background">
        <ScrollView flex={1}>
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$8">
            {specimenGroups.map((group) => (
              <Shelves key={group.title} group={group} amount={amount} />
            ))}
          </PageColumn>
        </ScrollView>
        <GalleryBar amount={amount} theme={choice} onAmount={setAmount} onTheme={setChoice} />
      </YStack>
    </Theme>
  );
}
