import { Folder, Inbox, Send } from '@tamagui/lucide-icons';
import { fireEvent, screen } from '@testing-library/react-native';
import { ScrollView, Text } from 'react-native';

import { inTheme, renderThemed } from '../testing/render';
import { InsteadOfTabs, PageTabs } from './page-tabs';

const tabs = [
  { name: 'files', label: 'Files', icon: Folder },
  { name: 'arrived', label: 'Arrived', icon: Inbox, count: 2 },
  { name: 'sent', label: 'Sent', icon: Send, count: 0 },
] as const;

type Name = (typeof tabs)[number]['name'];

const pageOf = (selected: Name, onSelect: (name: Name) => void = jest.fn()) => (
  <PageTabs label="Files" tabs={tabs} selected={selected} onSelect={onSelect}>
    <Text>{`page ${selected}`}</Text>
  </PageTabs>
);

const tab = (name: string) => screen.getByRole('tab', { name });

function measure(widths: readonly number[], seen: number) {
  const row = screen.UNSAFE_getByType(ScrollView);
  fireEvent(row, 'layout', { nativeEvent: { layout: { width: seen, height: 44, x: 0, y: 0 } } });
  tabs.forEach(({ name }, index) => {
    const layout = { width: widths[index], height: 44, x: 0, y: 0 };
    fireEvent(screen.getByTestId(`place of ${name}`), 'layout', { nativeEvent: { layout } });
  });
}

const lineTransform = () => {
  const { style } = screen.getByTestId('tab-line').props as { style: object };
  return JSON.stringify(style);
};

test('says which one is chosen and how much is new', () => {
  renderThemed(pageOf('files'));
  expect(tab('Files')).toBeSelected();
  expect(tab('Arrived, 2')).not.toBeSelected();
  expect(tab('Sent')).not.toBeSelected();
  expect(screen.getByText('page files')).toBeOnTheScreen();
  expect(screen.getByText('2')).toBeOnTheScreen();
  expect(screen.queryByText('0')).toBeNull();
});

test('a press chooses another one, the chosen one does nothing', () => {
  const onSelect = jest.fn();
  renderThemed(pageOf('files', onSelect));
  fireEvent.press(tab('Files'), { preventDefault: jest.fn() });
  expect(onSelect).not.toHaveBeenCalled();
  fireEvent.press(tab('Sent'));
  expect(onSelect).toHaveBeenCalledWith('sent');
});

test('the line stands below the chosen one', () => {
  const { rerender } = renderThemed(pageOf('arrived'));
  expect(screen.queryByTestId('tab-line')).toBeNull();
  measure([80, 110, 70], 360);
  expect(lineTransform()).toContain('"translateX":84');
  expect(lineTransform()).toContain('"scaleX":1.1');
  rerender(inTheme(pageOf('sent')));
  expect(lineTransform()).toContain('"translateX":194');
});

test('the chosen one stays in view when a count makes the row longer, unless somebody moved it', () => {
  const scrollTo = jest.spyOn(
    ScrollView.prototype as unknown as { scrollTo: (place: object) => void },
    'scrollTo',
  );
  renderThemed(pageOf('sent'));
  measure([80, 110, 70], 200);
  expect(scrollTo).toHaveBeenLastCalledWith({ x: 68, animated: false });
  measure([80, 130, 70], 200);
  expect(scrollTo).toHaveBeenLastCalledWith({ x: 88, animated: false });
  const row = screen.UNSAFE_getByType(ScrollView);
  fireEvent.scroll(row, { nativeEvent: { contentOffset: { x: 10, y: 0 } } });
  scrollTo.mockClear();
  measure([80, 150, 70], 200);
  expect(scrollTo).not.toHaveBeenCalled();
});

test('something else can stand in the place of the tabs', () => {
  renderThemed(
    <PageTabs
      label="Files"
      tabs={tabs}
      selected="files"
      onSelect={jest.fn()}
      instead={<Text>3 selected</Text>}
    >
      <Text>the list</Text>
    </PageTabs>,
  );
  expect(screen.getByText('3 selected')).toBeOnTheScreen();
  expect(screen.queryByRole('tab')).toBeNull();
  expect(screen.getByText('the list')).toBeOnTheScreen();
});

test('the page below can take the place of the tabs and gives it back', () => {
  const withPart = (part?: string) => (
    <PageTabs label="Files" tabs={tabs} selected="files" onSelect={jest.fn()}>
      <Text>the list</Text>
      {part ? (
        <InsteadOfTabs>
          <Text>{part}</Text>
        </InsteadOfTabs>
      ) : null}
    </PageTabs>
  );
  const { rerender } = renderThemed(withPart('1 selected'));
  expect(screen.getByText('1 selected')).toBeOnTheScreen();
  expect(screen.queryByRole('tab')).toBeNull();
  rerender(inTheme(withPart('2 selected')));
  expect(screen.getByText('2 selected')).toBeOnTheScreen();
  rerender(inTheme(withPart()));
  expect(tab('Files')).toBeSelected();
});
