import { coveredByKeyboard } from './covered-by-keyboard';

const screen = 900;
const page = { pageY: 120, height: 700 };

test('a page above a bar moves up by the part that the keyboard covers', () => {
  expect(coveredByKeyboard(page, 350, screen)).toBe(270);
});

test('a page that begins at the top of the screen moves up by the whole keyboard', () => {
  expect(coveredByKeyboard({ pageY: 0, height: screen }, 350, screen)).toBe(350);
});

test('the room for the system bar below a page may stay under the keyboard', () => {
  const whole = { pageY: 0, height: screen };
  expect(coveredByKeyboard(whole, 350, screen, 30)).toBe(320);
  expect(coveredByKeyboard(whole, 20, screen, 30)).toBe(0);
});

test('nothing moves without a keyboard, above a low keyboard or before the page is drawn', () => {
  expect(coveredByKeyboard(page, 0, screen)).toBe(0);
  expect(coveredByKeyboard(page, 60, screen)).toBe(0);
  expect(coveredByKeyboard(null, 350, screen)).toBe(0);
});
