import { closestFirst, EmptyState, Group, Row, SearchField } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { ScrollView, View, XStack } from 'tamagui';

import { textIn } from '@/components/keep-in-address';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { showNothing, useShownItem } from '@/navigation/details/shown-item';
import { hasDetails, useHasDetails } from '@/navigation/layout-store';

import { useBarChoice } from './bar-choice';
import { categories, type CategoryId, type Component } from './catalog';
import { CategoryPage } from './category-page';

const nothingChosen = {
  title: 'Choose a category',
  message: 'Its components appear here, with every state.',
};

const allComponents = categories.flatMap(({ id, title, icon, components }) =>
  components.map((component) => ({ component, id, title, icon })),
);

function wordsOf({ name, also = [], of = '', words = '' }: Component, category: string) {
  return { name, others: [words, ...also, of, category].join(' ') };
}

function open(category: CategoryId, view?: string): void {
  if (hasDetails()) router.setParams({ show: category, view });
  else router.push({ pathname: '/settings/components/[category]', params: { category, view } });
}

type Shown = { readonly shown: string | undefined; readonly component: string | undefined };

function Categories({ shown }: Pick<Shown, 'shown'>) {
  const beside = useHasDetails();
  return (
    <Group>
      {categories.map(({ id, title, inside, icon }) => (
        <Row
          key={id}
          title={title}
          detail={inside}
          icon={icon}
          shown={beside ? id === shown : undefined}
          onPress={() => open(id)}
        />
      ))}
    </Group>
  );
}

function Found({ typed, shown, component: at }: Shown & { readonly typed: string }) {
  const beside = useHasDetails();
  const found = closestFirst(allComponents, typed, ({ component, title }) =>
    wordsOf(component, title),
  );
  if (found.length === 0) {
    return (
      <EmptyState
        title="Nothing found"
        message="Try what it does, such as menu, date or loading."
      />
    );
  }
  return (
    <Group>
      {found.map(({ component: { name }, id, title, icon }) => (
        <Row
          key={name}
          title={name}
          detail={title}
          icon={icon}
          shown={beside ? id === shown && name === at : undefined}
          onPress={() => open(id, name)}
        />
      ))}
    </Group>
  );
}

export function ComponentsScreen() {
  const [typed, setTyped] = useState('');
  const { shown } = useShownItem();
  const component = textIn(useLocalSearchParams(), 'view');
  const choice = useBarChoice();
  return (
    <ListAndDetails
      shown={shown}
      nothing={nothingChosen}
      details={(id) => (
        <CategoryPage categoryId={id} component={component} choice={choice} leave={showNothing} />
      )}
    >
      <View flex={1} bg="$background">
        <PageColumn kind="text" pt={pageEdge} pb="$3">
          <XStack>
            <SearchField label="Find a component" value={typed} onChange={setTyped} />
          </XStack>
        </PageColumn>
        <ScrollView flex={1} keyboardShouldPersistTaps="handled">
          <PageColumn kind="text" pb={spaceBelow}>
            {typed.trim() ? (
              <Found typed={typed} shown={shown} component={component} />
            ) : (
              <Categories shown={shown} />
            )}
          </PageColumn>
        </ScrollView>
      </View>
    </ListAndDetails>
  );
}
