import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Text } from '@tsynapse/ui';
import { memo, type ComponentRef, type RefObject } from 'react';
import { YStack } from 'tamagui';

import type { Component, KnownCategory } from './catalog';
import { State, stateNames, type Example, type ExamplesByName, type ShownProps } from './example';
import { dataFor, type Amount } from './mock-data';

const asksNobody = new QueryClient({ defaultOptions: { queries: { enabled: false } } });

export const testIdOf = (name: string): string => `shelf-${name}`;

export type PlaceOfShelf = ComponentRef<typeof YStack> | null;
export type Places = RefObject<Map<string, PlaceOfShelf>>;

type ShelfProps = {
  readonly component: Component;
  readonly example: Example | undefined;
  readonly amount: Amount;
  readonly places: Places | undefined;
};

export type ShelvesProps = {
  readonly category: KnownCategory;
  readonly examples: ExamplesByName;
  readonly amount: Amount;
  readonly places?: Places;
};

function OtherStates({ data, states }: ShownProps & Pick<Example, 'states'>) {
  if (!states || states === 'only shows') return null;
  return stateNames.map((name) => {
    const Shown = states[name];
    return typeof Shown === 'string' ? null : (
      <State key={name} name={name}>
        <Shown data={data} />
      </State>
    );
  });
}

const Shelf = memo(function Shelf({ component, example, amount, places }: ShelfProps) {
  if (!example) return null;
  const { name, also = [], of } = component;
  const { Shown, states } = example;
  const about = [of && `of ${of}`, also.length > 0 && `with ${also.join(', ')}`].filter(Boolean);
  const data = dataFor(amount);
  return (
    <YStack ref={(shelf) => void places?.current.set(name, shelf)} gap="$3" testID={testIdOf(name)}>
      <YStack>
        <Text role="heading" aria-level={3} fontSize="$4" fontWeight="600">
          {name}
        </Text>
        {about.length > 0 ? (
          <Text fontSize="$1" color="$textMuted">
            {about.join(', ')}
          </Text>
        ) : null}
      </YStack>
      <Shown key={amount} data={data} />
      <OtherStates key={`states of ${amount}`} data={data} states={states} />
    </YStack>
  );
});

export function Shelves({ category, examples, amount, places }: ShelvesProps) {
  return (
    <QueryClientProvider client={asksNobody}>
      {category.components.map((component) => (
        <Shelf
          key={component.name}
          component={component}
          example={examples[component.name]}
          amount={amount}
          places={places}
        />
      ))}
    </QueryClientProvider>
  );
}
