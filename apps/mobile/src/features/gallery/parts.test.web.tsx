import { Text } from 'tamagui';

import { Breadcrumb } from '@tsynapse/ui/content/breadcrumb';
import { Carousel } from '@tsynapse/ui/content/carousel';
import { PageDots } from '@tsynapse/ui/content/page-dots';
import { SplitButton } from '@tsynapse/ui/content/split-button';
import { Toolbar } from '@tsynapse/ui/content/toolbar';
import { Button } from '@tsynapse/ui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const one = (selector: string) => document.querySelector<HTMLElement>(selector);
const named = (name: string) => one(`[aria-label="${name}"]`);

const press = (key: string) =>
  doing(() => {
    one('[role=slider]')?.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
  });

test('only the slide in view can be reached, and the buttons say where they lead', async () => {
  const leave = await drawInBrowser(
    <Carousel
      label="Computers"
      items={['Desk', 'Laptop', 'Attic']}
      keyOf={(name) => name}
      show={(name) => <Text>{name}</Text>}
    />,
  );
  const reached = () =>
    Array.from(document.querySelectorAll('[aria-roledescription=slide]:not([inert])')).map(
      ({ textContent }) => textContent,
    );
  expect(reached()).toEqual(['Desk']);
  expect(named('No earlier one')?.getAttribute('aria-disabled')).toBe('true');
  await doing(() => named('On to 2 of 3')?.click());
  expect(reached()).toEqual(['Laptop']);
  await press('End');
  expect(reached()).toEqual(['Attic']);
  expect(named('No later one')?.getAttribute('aria-disabled')).toBe('true');
  expect(named('No later one')?.matches(':disabled')).toBe(false);
  await doing(() => named('Back to 2 of 3')?.click());
  expect(reached()).toEqual(['Laptop']);
  await leave();
});

test('the keys turn the dots, and not past the ends', async () => {
  const onChange = jest.fn();
  const leave = await drawInBrowser(
    <PageDots label="Pictures" page={3} pages={3} onChange={onChange} />,
  );
  expect(one('[role=slider]')?.getAttribute('aria-valuetext')).toBe('Page 3 of 3');
  await press('ArrowRight');
  expect(onChange).not.toHaveBeenCalled();
  await press('ArrowLeft');
  await press('Home');
  expect(onChange.mock.calls).toEqual([[2], [1]]);
  await leave();
});

test('a long way keeps its ends, and the pages between wait behind a button', async () => {
  const open = jest.fn();
  const steps = ['Home', 'Projects', 'Shop', 'Notes'].map((name) => ({
    key: name,
    name,
    onPress: () => {
      open(name);
    },
  }));
  const leave = await drawInBrowser(<Breadcrumb steps={steps} here="Today" />);
  const parts = Array.from(document.querySelectorAll('[role=listitem]'));
  expect(parts.map(({ textContent }) => textContent)).toEqual(['Home', '', 'Notes', 'Today']);
  expect(one('[aria-current=page]')?.textContent).toBe('Today');
  expect(named('2 pages between')).not.toBeNull();
  await doing(() => parts[2]?.querySelector('button')?.click());
  expect(open.mock.calls).toEqual([['Notes']]);
  await leave();
});

test('the two halves of a split button do two things, and none while it is busy', async () => {
  const save = jest.fn();
  const draw = (busy: boolean) =>
    drawInBrowser(
      <SplitButton
        busy={busy}
        more="Other ways"
        items={[{ name: 'copy', label: 'Save a copy', run: jest.fn() }]}
        onPress={save}
      >
        Save
      </SplitButton>,
    );
  const leave = await draw(false);
  await doing(() => named('Other ways')?.click());
  expect(save).not.toHaveBeenCalled();
  await doing(() => one('[role=group] button')?.click());
  expect(save).toHaveBeenCalledTimes(1);
  await leave();
  const leaveBusy = await draw(true);
  expect(one('[role=group] button')?.matches(':disabled')).toBe(false);
  for (const half of document.querySelectorAll<HTMLElement>('[role=group] button')) {
    await doing(() => half.click());
  }
  expect(save).toHaveBeenCalledTimes(1);
  await leaveBusy();
});

test('a toolbar is one stop for the Tab key, and the arrows go through its buttons', async () => {
  const onPress = jest.fn();
  const leave = await drawInBrowser(
    <Toolbar label="Keys">
      <Button onPress={onPress}>One</Button>
      <Button disabled>Two</Button>
      <Button busy>Three</Button>
      <Button onPress={onPress}>Four</Button>
    </Toolbar>,
  );
  const go = async (key: string) => {
    await doing(() =>
      document.activeElement?.dispatchEvent(
        new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }),
      ),
    );
    return document.activeElement?.textContent;
  };
  await doing(() => one('[role=toolbar]')?.focus());
  expect(document.activeElement?.textContent).toBe('One');
  expect(document.querySelectorAll('[role=toolbar] [tabindex="0"]')).toHaveLength(1);
  expect(await go('ArrowRight')).toBe('Three');
  expect(await go('ArrowRight')).toBe('Four');
  expect(await go('ArrowRight')).toBe('One');
  expect(await go('End')).toBe('Four');
  await doing(() => (document.activeElement as HTMLElement).click());
  expect(onPress).toHaveBeenCalledTimes(1);
  await leave();
});
