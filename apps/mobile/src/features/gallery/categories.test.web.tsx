import axe from 'axe-core';

import { drawInBrowser } from '@/testing/draw-in-browser';

import { categories } from './catalog';
import { examplesOf } from './examples-of';
import { Shelves } from './shelves';

const needsRealLayout = { 'color-contrast': { enabled: false }, 'target-size': { enabled: false } };

const drawnWithoutTheHub = categories
  .map((category) => ({
    ...category,
    components: category.components.filter(({ of }) => of === undefined),
  }))
  .filter(({ components }) => components.length > 0);

test.each(drawnWithoutTheHub)(
  'everything in $title has names, roles and values that a screen reader understands',
  async (category) => {
    const { examples } = await examplesOf[category.id].load();
    const leave = await drawInBrowser(
      <Shelves category={category} examples={examples} amount="usual" />,
    );
    expect(document.querySelectorAll('[data-testid^=shelf-]')).toHaveLength(
      category.components.length,
    );
    const { violations, passes } = await axe.run(document.body, {
      rules: { ...needsRealLayout, region: { enabled: false } },
    });
    expect(passes.length).toBeGreaterThan(0);
    expect(
      violations.map(({ help, nodes }) => [help, ...nodes.map(({ html }) => html.slice(0, 200))]),
    ).toEqual([]);
    await leave();
  },
);
