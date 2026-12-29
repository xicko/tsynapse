import { render, screen } from '@testing-library/react-native';
import { Fragment, type ReactNode } from 'react';
import { Text, View } from 'react-native';

const Dialog = () => (
  <View accessibilityViewIsModal>
    <Text>In the dialog</Text>
  </View>
);

const Page = ({ children }: { children?: ReactNode }) => (
  <>
    <View>
      <Text>On the page</Text>
    </View>
    {children}
  </>
);

test.each([
  [
    'beside the page',
    <Fragment key="beside">
      <Page />
      <Dialog />
    </Fragment>,
  ],
  [
    'inside the page',
    <Page key="inside">
      <Dialog />
    </Page>,
  ],
])('a test does not find what an open dialog %s hides', (_, shown) => {
  render(<View>{shown}</View>);
  expect(screen.getByText('In the dialog')).toBeOnTheScreen();
  expect(screen.queryByText('On the page')).toBeNull();
  expect(screen.getByText('On the page', { includeHiddenElements: true })).toBeOnTheScreen();
});
