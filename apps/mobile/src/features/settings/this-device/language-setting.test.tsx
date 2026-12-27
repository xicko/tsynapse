import { fireEvent, screen } from '@testing-library/react-native';

import { chosenLanguage } from '@/language/language';
import { renderInApp } from '@/testing/render-in-app';

import { LanguageSetting } from './language-setting';
import { reload } from '../reload';

jest.mock('../reload', () => ({ reload: jest.fn() }));

const press = (name: string) => fireEvent.press(screen.getByRole('radio', { name }));

test('another language starts the interface again, the same one does not', () => {
  renderInApp(<LanguageSetting />);
  press('English');
  expect(reload).not.toHaveBeenCalled();
  press('Монгол');
  expect(reload).toHaveBeenCalledTimes(1);
  expect(chosenLanguage()).toBe('mn');
});
