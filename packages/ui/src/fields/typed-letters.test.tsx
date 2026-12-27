import { screen } from '@testing-library/react-native';

import { SearchField } from '../components/search-field';
import { TextField } from '../components/text-field';
import { TimeField } from '../dates/time-field';
import { TextBox } from './text-box';
import { renderThemed } from '../testing/render';

const nothing = () => undefined;

test.each([
  ['a line', <TextField key="line" label="Field" />],
  ['a box', <TextBox key="box" label="Field" value="" minH={80} />],
  ['a search', <SearchField key="search" label="Field" value="" onChange={nothing} />],
])('the letters of %s are large enough that Safari does not zoom in', (_, field) => {
  renderThemed(field);
  expect(screen.getByLabelText('Field')).toHaveStyle({ fontSize: 16 });
});

test('a time that is pressed has letters like one that is typed', () => {
  renderThemed(<TimeField label="Time" value="09:00" onChange={nothing} />);
  expect(screen.getByText('09:00')).toHaveStyle({ fontSize: 16 });
});
