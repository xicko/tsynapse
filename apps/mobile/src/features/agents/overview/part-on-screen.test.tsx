import { renderRouter, screen } from 'expo-router/testing-library';
import { Text } from 'react-native';

import { usePageOnScreen, useTellPart } from './part-on-screen';

function Page() {
  return <Text>{usePageOnScreen()}</Text>;
}

function Load() {
  useTellPart('/agents/load');
  return <Page />;
}

test.each([
  ['/agents', '/agents'],
  ['/agents?tab=load', '/agents/'],
  ['/notes?tab=load', '/notes'],
])('before a page says its part, the address %s says %s', (initialUrl, page) => {
  void renderRouter({ agents: Page, notes: Page }, { initialUrl });
  expect(screen.getByText(page)).toBeOnTheScreen();
});

test('what the page says wins over its address', () => {
  void renderRouter({ agents: Load }, { initialUrl: '/agents' });
  expect(screen.getByText('/agents/load')).toBeOnTheScreen();
});
