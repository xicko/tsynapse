import { act, screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { showToast, ToastHost } from './toast';

test('a toast shows its title and message', () => {
  renderThemed(<ToastHost />);
  act(() => showToast({ title: 'Not saved', message: 'The hub is busy', tone: 'error' }));
  expect(screen.getByText('Not saved')).toBeOnTheScreen();
  expect(screen.getByText('The hub is busy')).toBeOnTheScreen();
});
