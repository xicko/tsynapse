import { fireEvent, screen } from '@testing-library/react-native';

import { inTheme, renderThemed } from '../testing/render';
import { SearchField } from './search-field';

test('gives on what is typed and offers to clear it', () => {
  const change = jest.fn();
  const { rerender } = renderThemed(
    <SearchField label="Search files" value="" onChange={change} />,
  );
  fireEvent.changeText(screen.getByRole('searchbox', { name: 'Search files' }), 'photo');
  expect(change).toHaveBeenCalledWith('photo');
  expect(screen.queryByRole('button')).toBeNull();
  rerender(inTheme(<SearchField label="Search files" value="photo" onChange={change} />));
  fireEvent.press(screen.getByRole('button', { name: 'Clear the search' }));
  expect(change).toHaveBeenLastCalledWith('');
});
