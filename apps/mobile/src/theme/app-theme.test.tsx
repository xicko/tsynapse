import { act, render, screen } from '@testing-library/react-native';
import { Button, Text } from '@tsynapse/ui';
import { ProgressRing } from '@tsynapse/ui/show/progress-ring';

import { AppTheme } from './app-theme';
import { useThemeStore } from './theme-store';

const { choose, chooseColor } = useThemeStore.getState();

afterEach(() => act(() => chooseColor('indigo')));

test('everything takes the chosen color at once, also what lies on it', () => {
  render(
    <AppTheme>
      <Button look="primary">Send</Button>
      <Text color="$accentText">Open the page</Text>
      <ProgressRing label="Room" percent={40} />
    </AppTheme>,
  );
  const button = () => screen.getByRole('button', { name: 'Send' });
  act(() => choose('dark'));
  expect(button()).toHaveStyle({ backgroundColor: '#5865ea' });
  act(() => chooseColor('graphite'));
  expect(button()).toHaveStyle({ backgroundColor: '#d4d7e4' });
  expect(screen.getByText('Send')).toHaveStyle({ color: '#14151b' });
  expect(screen.getByText('Open the page')).toHaveStyle({ color: '#dcdee5' });
  expect(JSON.stringify(screen.toJSON())).not.toMatch(/#5865ea|#a5afff/);
  act(() => choose('light'));
  expect(button()).toHaveStyle({ backgroundColor: '#3d3f49' });
});
