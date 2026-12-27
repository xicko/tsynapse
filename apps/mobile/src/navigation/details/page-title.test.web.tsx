import { useState } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { PaneWidth } from '../layout-store';

import { PageTitle } from './page-title';
import { HasKeyboard } from './side';

jest.mock('expo-router', () => ({ useIsFocused: () => true }));

function TwoSides() {
  const [active, setActive] = useState('Left');
  return ['Left', 'Right'].map((name) => (
    <PaneWidth key={name} value={500}>
      <HasKeyboard value={name === active}>
        <PageTitle>{name}</PageTitle>
        <button onClick={() => setActive(name)} />
      </HasKeyboard>
    </PaneWidth>
  ));
}

test('the window has the name of the side that has the keyboard', async () => {
  const remove = await drawInBrowser(<TwoSides />);
  const [left, right] = document.querySelectorAll('button');
  expect(document.title).toBe('Left · tsynapse');
  await doing(() => right?.click());
  expect(document.title).toBe('Right · tsynapse');
  await doing(() => left?.click());
  expect(document.title).toBe('Left · tsynapse');
  await remove();
});
