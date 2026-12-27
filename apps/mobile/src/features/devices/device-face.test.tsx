import { screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { DeviceFace } from './device-face';

const hub = installFakeHub();
const face = (name: string) =>
  screen.findByTestId(`face of ${name}`, { includeHiddenElements: true });

test.each([
  ['its character', createDevice({ config: { character: 'penguin' } }), 'penguin'],
  [
    'its character while it is off',
    createDevice({ online: false, config: { character: 'owl' } }),
    'owl',
  ],
  [
    'its kind when the owner wants no character',
    createDevice({ config: { character: 'none' } }),
    'phone',
  ],
  ['its kind when the hub names none', createDevice({ os: 'linux' }), 'unknown'],
  ['the picture of any device once it is removed', undefined, 'unknown'],
])('a device shows %s, in a square that keeps its size', async (_, device, name) => {
  renderWithHub(hub, <DeviceFace device={device} size={24} />);
  expect(await face(name)).toHaveStyle({ width: 24, height: 24, flexShrink: 0 });
  expect(screen.queryByTestId(`face of ${name}`)).toBeNull();
});
