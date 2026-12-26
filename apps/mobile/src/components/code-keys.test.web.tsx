import { CodeField } from '@tsynapse/ui/fields/code-field';
import { useState } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

function Code() {
  const [code, setCode] = useState('4819');
  return <CodeField autoFocus label="Code" value={code} onChange={setCode} />;
}

const placeWithTheRing = () =>
  [...document.querySelectorAll<HTMLElement>('[aria-hidden="true"] > *')].findIndex((place) =>
    place.className.includes('outlineWidth'),
  );

test('the ring is where the next digit goes', async () => {
  const leave = await drawInBrowser(<Code />);
  const field = document.querySelector('input');
  expect(placeWithTheRing()).toBe(4);
  await doing(() => {
    field?.setSelectionRange(1, 1);
    document.dispatchEvent(new Event('selectionchange'));
  });
  expect(placeWithTheRing()).toBe(1);
  await leave();
});
