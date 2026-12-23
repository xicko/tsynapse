import { screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { Button } from './button';
import { SteadyCaption } from './steady-caption';

const captions = ['Copy', 'Could not copy'];

test('a caption keeps the room of the longest one and says only what is shown', () => {
  renderThemed(
    <Button>
      <SteadyCaption shown="Copy" others={captions} />
    </Button>,
  );
  expect(screen.getByRole('button', { name: 'Copy' })).toBeOnTheScreen();
  expect(screen.queryByText('Could not copy')).toBeNull();
  expect(screen.getByText('Could not copy', { includeHiddenElements: true })).toBeOnTheScreen();
});

test('a busy button keeps its words and shows no icon beside them', () => {
  renderThemed(<Button busy>Allow</Button>);
  expect(screen.getByRole('button', { name: 'Allow', busy: true })).toBeDisabled();
  expect(screen.getByText('Allow', { includeHiddenElements: true })).toHaveStyle({ opacity: 0 });
});
