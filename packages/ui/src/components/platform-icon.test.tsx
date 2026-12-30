import { screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { PlatformIcon } from './platform-icon';

test.each([
  ['windows', 'Windows'],
  ['macOS', 'macOS'],
  ['iOS', 'iOS'],
  ['android', 'Android'],
  ['linux', 'Linux'],
])('%s has an icon with the name %s', (platform, name) => {
  renderThemed(<PlatformIcon platform={platform} />);
  expect(screen.getByLabelText(name)).toBeOnTheScreen();
});

test('an unknown platform has none', () => {
  renderThemed(<PlatformIcon platform="plan9" />);
  expect(screen.queryByLabelText('plan9')).toBeNull();
});
