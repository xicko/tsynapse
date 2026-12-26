import { ChoiceGroup, DirectionProvider } from '@tsynapse/ui';
import { ChoiceList } from '@tsynapse/ui/choices/choice-list';
import { Segments } from '@tsynapse/ui/choices/segments';
import { useState, type ReactElement } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const days = [
  { value: 'mon', label: 'Monday' },
  { value: 'tue', label: 'Tuesday', disabled: true },
  { value: 'wed', label: 'Wednesday' },
  { value: 'thu', label: 'Thursday' },
];

type Shown = (props: {
  readonly label: string;
  readonly error: string;
  readonly choices: typeof days;
  readonly selected: string | undefined;
  readonly onSelect: (day: string) => void;
}) => ReactElement;

type DaysProps = { readonly Shape: Shown; readonly first?: string };

function Days({ Shape, first }: DaysProps) {
  const [day, setDay] = useState(first);
  return <Shape label="Day" error="Not this one" choices={days} selected={day} onSelect={setDay} />;
}

const shapes: readonly (readonly [string, Shown])[] = [
  ['a list', ChoiceList],
  ['segments', Segments],
  ['a group of buttons', ChoiceGroup],
];

const radios = () => Array.from(document.querySelectorAll<HTMLElement>('[role=radio]'));
const chosen = () => radios().map((radio) => radio.getAttribute('aria-checked') === 'true');
const focused = () => radios().findIndex((radio) => radio === document.activeElement);
const tabStops = () => radios().map(({ tabIndex }) => tabIndex);
const group = () => document.querySelector<HTMLElement>('[role=radiogroup]');

const press = (key: string, release = 20) =>
  doing(() => {
    const on = document.activeElement;
    on?.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
    const letGo = () => on?.dispatchEvent(new KeyboardEvent('keyup', { key, bubbles: true }));
    if (release === 0) letGo();
    else setTimeout(letGo, release);
  });

test.each(shapes)(
  'the arrow keys choose in %s, which is one stop of the tab key',
  async (_, Shape) => {
    const leave = await drawInBrowser(<Days Shape={Shape} first="mon" />);
    await doing(() => group()?.focus());
    expect(focused()).toBe(0);
    await press('ArrowDown');
    expect(focused()).toBe(2);
    expect(chosen()).toEqual([false, false, true, false]);
    await press('ArrowRight');
    await press('ArrowRight');
    expect(chosen()).toEqual([true, false, false, false]);
    await press('ArrowUp');
    expect(chosen()).toEqual([false, false, false, true]);
    expect(tabStops()).toEqual([-1, -1, -1, 0]);
    await leave();
  },
);

test('an arrow key that is let go at once chooses, too, and only once', async () => {
  const choose = jest.fn();
  const leave = await drawInBrowser(
    <Segments label="Day" choices={days} selected="mon" onSelect={choose} />,
  );
  await doing(() => group()?.focus());
  await press('ArrowDown', 0);
  expect(focused()).toBe(2);
  expect(choose.mock.calls).toEqual([['wed']]);
  await leave();
});

test('from right to left the left arrow goes on', async () => {
  const leave = await drawInBrowser(
    <DirectionProvider dir="rtl">
      <Days Shape={Segments} first="wed" />
    </DirectionProvider>,
  );
  await doing(() => radios()[2]?.focus());
  await press('ArrowLeft');
  expect(chosen()).toEqual([false, false, false, true]);
  await leave();
});

test('a group says that it is wrong, and why', async () => {
  const leave = await drawInBrowser(<Days Shape={ChoiceList} />);
  expect(group()?.getAttribute('aria-invalid')).toBe('true');
  const why = document.getElementById(group()?.getAttribute('aria-describedby') ?? '');
  expect(why?.textContent).toBe('Not this one');
  expect(chosen()).toEqual([false, false, false, false]);
  await leave();
});
