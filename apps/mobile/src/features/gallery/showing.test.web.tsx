import { Accordion } from '@tsynapse/ui/show/accordion';
import { Link } from '@tsynapse/ui/show/link';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const parts = ['One', 'Two', 'Three'].map((title) => ({
  value: title,
  title,
  disabled: title === 'Two',
  children: `Words of ${title}`,
}));

const heads = () => Array.from(document.querySelectorAll<HTMLElement>('[aria-expanded]'));
const focused = () => heads().findIndex((head) => head === document.activeElement);
const press = (key: string) =>
  doing(() => {
    document.activeElement?.dispatchEvent(
      new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }),
    );
  });

test('the arrow keys go from head to head of an accordion', async () => {
  const leave = await drawInBrowser(<Accordion parts={parts} />);
  await doing(() => heads()[0]?.focus());
  await press('ArrowDown');
  expect(focused()).toBe(2);
  await press('ArrowDown');
  expect(focused()).toBe(0);
  await press('End');
  expect(focused()).toBe(2);
  await leave();
});

test('an open part of an accordion is found by its head', async () => {
  const leave = await drawInBrowser(<Accordion parts={parts} level={2} />);
  const [first] = heads();
  expect(first?.closest('[role=heading]')?.getAttribute('aria-level')).toBe('2');
  expect(first?.hasAttribute('aria-controls')).toBe(false);
  await doing(() => first?.click());
  const part = document.getElementById(first?.getAttribute('aria-controls') ?? '');
  expect(part?.textContent).toBe('Words of One');
  await leave();
});

const links = () => Array.from(document.querySelectorAll<HTMLElement>('[role=link]'));
const click = (link: HTMLElement | undefined, held: MouseEventInit = {}) => {
  const event = new MouseEvent('click', { bubbles: true, cancelable: true, ...held });
  event.preventDefault = jest.fn(event.preventDefault.bind(event));
  link?.dispatchEvent(event);
  return event;
};

test('a link is a real one, so a new tab and its menu work, and a press can stay here', async () => {
  const open = jest.fn();
  const leave = await drawInBrowser(
    <>
      <Link to="/devices" onPress={open}>
        Devices
      </Link>
      <Link external to="https://example.com/">
        Outside
      </Link>
      <Link to="javascript:alert(1)">Bad</Link>
    </>,
  );
  const [devices, outside, bad] = links();
  expect(devices?.tagName).toBe('A');
  expect(devices?.getAttribute('href')).toBe('/devices');
  expect(outside?.getAttribute('rel')).toBe('noopener noreferrer');
  expect(bad?.hasAttribute('href')).toBe(false);
  await doing(() => click(devices, { ctrlKey: true }));
  expect(open).not.toHaveBeenCalled();
  await doing(() => {
    expect(click(devices).defaultPrevented).toBe(true);
  });
  expect(open).toHaveBeenCalledTimes(1);
  await leave();
});

test('a link without an address is reached and opened with the keys', async () => {
  const open = jest.fn();
  const leave = await drawInBrowser(<Link onPress={open}>Device</Link>);
  const [device] = links();
  await doing(() => device?.focus());
  expect(document.activeElement).toBe(device);
  await press('Enter');
  expect(open).toHaveBeenCalledTimes(1);
  await leave();
});
