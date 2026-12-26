import axe from 'axe-core';

import { drawInBrowser } from '@/testing/draw-in-browser';

import { families } from './families';
import { Shelves } from './shelves';

const needsRealLayout = { 'color-contrast': { enabled: false }, 'target-size': { enabled: false } };

test.each(families.filter(({ specimens }) => specimens.length > 0))(
  'every state of the family $folder has names, roles and values that a screen reader understands',
  async (family) => {
    const leave = await drawInBrowser(<Shelves group={family} amount="usual" />);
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
