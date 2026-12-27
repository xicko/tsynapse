import { useState, type ReactElement } from 'react';

import { Button } from '../components/button';
import { Group } from '../components/group';
import { moreWords } from './show-more';

type FirstRowsProps<Item> = {
  readonly items: readonly Item[];
  readonly few: number;
  readonly more?: (hidden: number) => string;
  readonly children: (item: Item, index: number) => ReactElement;
};

export function FirstRows<Item>({ items, few, more = moreWords, children }: FirstRowsProps<Item>) {
  const [all, setAll] = useState(false);
  const hidden = all || items.length <= few + 1 ? 0 : items.length - few;
  return (
    <>
      <Group>{items.slice(0, items.length - hidden).map(children)}</Group>
      {hidden > 0 ? (
        <Button look="outline" self="flex-start" onPress={() => setAll(true)}>
          {more(hidden)}
        </Button>
      ) : null}
    </>
  );
}
