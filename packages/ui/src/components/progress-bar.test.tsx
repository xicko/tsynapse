import { screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';

import { fullnessOf } from './fullness';
import { ProgressBar } from './progress-bar';

test('a bar says how far it is, and never more than all', () => {
  renderThemed(<ProgressBar label="Upload" percent={142} />);
  expect(screen.getByRole('progressbar', { name: 'Upload' })).toHaveProp('aria-valuenow', 100);
});

test('it is close to full from 80 percent on, and full at 100', () => {
  expect([0, 79, 80, 99, 100].map(fullnessOf)).toEqual(['calm', 'calm', 'close', 'close', 'full']);
});
