import { EmptyState, Button, LoadingState } from '@tsynapse/ui';
import { Suspense } from 'react';
import { ScrollView, useColorScheme } from 'react-native';
import { Theme, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { PageTitle } from '@/navigation/details/page-title';

import type { BarChoice } from './bar-choice';
import { categoryOf, type KnownCategory } from './catalog';
import { examplesOf } from './examples-of';
import { GalleryBar } from './gallery-bar';
import { InDirection } from './in-direction';
import { useScrollToPlace } from './use-scroll-to-place';

type CategoryPageProps = {
  readonly categoryId: string;
  readonly component: string | undefined;
  readonly choice: BarChoice;
  readonly leave: () => void;
};

type ShownCategoryProps = Pick<CategoryPageProps, 'component' | 'choice'> & {
  readonly category: KnownCategory;
};

function ShownCategory({ category, component, choice }: ShownCategoryProps) {
  const { id, title } = category;
  const { LoadedShelves } = examplesOf[id];
  const system = useColorScheme() === 'light' ? 'light' : 'dark';
  const { scroll, content, places } = useScrollToPlace(component);
  return (
    <Theme name={choice.theme === 'system' ? system : choice.theme}>
      <YStack flex={1} bg="$background">
        <PageTitle>{title}</PageTitle>
        <ScrollView
          role="group"
          aria-label={title}
          tabIndex={0}
          scrollEventThrottle={16}
          {...scroll}
        >
          <PageColumn ref={content} kind="text" pt={pageEdge} pb={spaceBelow}>
            <InDirection direction={choice.direction}>
              <Suspense fallback={<LoadingState message={`Loading ${title.toLowerCase()}…`} />}>
                <LoadedShelves category={category} amount={choice.data} places={places} />
              </Suspense>
            </InDirection>
          </PageColumn>
        </ScrollView>
        <GalleryBar {...choice} />
      </YStack>
    </Theme>
  );
}

export function CategoryPage({ categoryId, leave, ...shown }: CategoryPageProps) {
  const category = categoryOf(categoryId);
  if (category) return <ShownCategory key={categoryId} category={category} {...shown} />;
  return (
    <EmptyState
      title="No such components"
      message="They have another name now, or the link is old."
    >
      <Button onPress={leave}>Show all components</Button>
    </EmptyState>
  );
}
