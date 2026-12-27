import { lazy } from 'react';

import type { CategoryId } from './catalog';
import type { ExamplesByName } from './example';
import { Shelves, type ShelvesProps } from './shelves';

type Loaded = { readonly examples: ExamplesByName };

function from(load: () => Promise<Loaded>) {
  const LoadedShelves = lazy(async () => {
    const { examples } = await load();
    return {
      default: (props: Omit<ShelvesProps, 'examples'>) => (
        <Shelves examples={examples} {...props} />
      ),
    };
  });
  return { load, LoadedShelves };
}

export const examplesOf: Readonly<Record<CategoryId, ReturnType<typeof from>>> = {
  buttons: from(() => import('./examples/buttons')),
  fields: from(() => import('./examples/fields')),
  choices: from(() => import('./examples/choices')),
  dates: from(() => import('./examples/dates')),
  rows: from(() => import('./examples/rows')),
  tabs: from(() => import('./examples/tabs')),
  charts: from(() => import('./examples/charts')),
  messages: from(() => import('./examples/messages')),
  sheets: from(() => import('./examples/sheets')),
  marks: from(() => import('./examples/marks')),
  agents: from(() => import('./examples/agents')),
  movement: from(() => import('./examples/movement')),
};
