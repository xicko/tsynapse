import { Info } from '@tamagui/lucide-icons';
import { fireEvent, screen } from '@testing-library/react-native';
import { Modal } from 'react-native';
import { Text } from 'tamagui';

import { IconButton } from '../components/icon-button';
import { coversPage } from '../components/page-covers';
import { renderThemed } from '../testing/render';
import { Popover } from './popover';

test('on a phone the button for going back closes it, and so does a press beside it', () => {
  renderThemed(
    <Popover
      title="What this means"
      opener={(opens) => <IconButton {...opens} label="Explain" icon={Info} />}
    >
      <Text>The backup is complete.</Text>
    </Popover>,
  );
  const isOpen = () => screen.UNSAFE_getByType(Modal).props.visible === true;

  fireEvent.press(screen.getByRole('button', { name: 'Explain' }));
  expect(isOpen()).toBe(true);
  expect(coversPage()).toBe(true);
  fireEvent(screen.UNSAFE_getByType(Modal), 'requestClose');
  expect(isOpen()).toBe(false);
  expect(coversPage()).toBe(false);

  fireEvent.press(screen.getByRole('button', { name: 'Explain' }));
  fireEvent.press(screen.getByRole('button', { name: 'Close' }));
  expect(isOpen()).toBe(false);
});
