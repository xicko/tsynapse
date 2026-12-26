import { fireEvent, screen } from '@testing-library/react-native';

import { renderThemed } from '../testing/render';
import { PageDots } from './page-dots';

test('a screen reader hears the page and turns it, but not past the last one', () => {
  const onChange = jest.fn();
  renderThemed(<PageDots label="Pictures" page={40} pages={40} onChange={onChange} />);
  const dots = screen.getByRole('slider', { name: 'Pictures' });
  expect(dots).toHaveAccessibilityValue({ min: 1, max: 40, now: 40, text: 'Page 40 of 40' });
  fireEvent(dots, 'accessibilityAction', { nativeEvent: { actionName: 'increment' } });
  expect(onChange).not.toHaveBeenCalled();
  fireEvent(dots, 'accessibilityAction', { nativeEvent: { actionName: 'decrement' } });
  expect(onChange).toHaveBeenCalledWith(39);
});
