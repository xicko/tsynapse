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

test('a search that is off for now cannot be typed into or cleared', () => {
  renderThemed(<SearchField disabled label="Search files" value="photo" onChange={jest.fn()} />);
  const field = screen.getByRole('searchbox', { name: 'Search files', disabled: true });
  expect(field.props.readOnly).toBe(true);
  expect(screen.queryByRole('button')).toBeNull();
});
