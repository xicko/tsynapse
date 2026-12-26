import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { useColorScheme } from 'react-native';
import { ScrollView, Theme, YStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { themeChoices, type ThemeChoice } from '@/theme/theme-store';

import { GalleryBar } from './gallery-bar';
import { directions, InDirection, type Direction } from './in-direction';
import { amounts, type Amount } from './mock-data';
import { Shelves } from './shelves';
import { specimenGroups } from './specimen-groups';

const asksNobody = new QueryClient({ defaultOptions: { queries: { enabled: false } } });

export function GalleryScreen() {
  const address = useLocalSearchParams();
  const system = useColorScheme() === 'light' ? 'light' : 'dark';
  const [amount, setAmount] = useState<Amount>(
    () => amounts.find((one) => one === textIn(address, 'data')) ?? 'usual',
  );
  const [choice, setChoice] = useState<ThemeChoice>(
    () => themeChoices.find((one) => one === textIn(address, 'theme')) ?? 'system',
  );
  const [direction, setDirection] = useState<Direction>(
    () => directions.find((one) => one === textIn(address, 'direction')) ?? 'ltr',
  );
  useKeepInAddress({ data: amount, theme: choice, direction });
  return (
    <Theme name={choice === 'system' ? system : choice}>
      <YStack flex={1} bg="$background">
        <ScrollView flex={1}>
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$8">
            <QueryClientProvider client={asksNobody}>
              <InDirection direction={direction}>
                {specimenGroups.map((group) => (
                  <Shelves key={group.title} group={group} amount={amount} />
                ))}
              </InDirection>
            </QueryClientProvider>
          </PageColumn>
        </ScrollView>
        <GalleryBar
          amount={amount}
          theme={choice}
          direction={direction}
          onAmount={setAmount}
          onTheme={setChoice}
          onDirection={setDirection}
        />
      </YStack>
    </Theme>
  );
}
