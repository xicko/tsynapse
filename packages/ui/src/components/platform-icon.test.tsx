import { screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { PlatformIcon } from './platform-icon';

test.each(['windows', 'macOS', 'iOS', 'android', 'linux'])('%s has an icon', (platform) => {
  renderThemed(<PlatformIcon platform={platform} />);
  expect(screen.getByLabelText(platform)).toBeOnTheScreen();
});

test('an unknown platform has none', () => {
  renderThemed(<PlatformIcon platform="plan9" />);
  expect(screen.queryByLabelText('plan9')).toBeNull();
});
