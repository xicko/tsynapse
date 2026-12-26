import { oneTimeCodeOf } from './one-time-code';

test.each([
  ['Your verification code is 482913.', '482913'],
  ['482 913 is your code. It ends in 10 min.', '482913'],
  ['G-771204 is your Google verification code.', '771204'],
  ['Code: 0042', '0042'],
  ['Таны баталгаажуулах код: 55102', '55102'],
  ['Card 4411, OTP 903311 for 25000 MNT', '903311'],
  ['Code for order #44120: 6127', '6127'],
])('%s', (text, code) => {
  expect(oneTimeCodeOf(text)).toBe(code);
});

test.each([
  ['Dinner at 1830?'],
  ['Your order 99120344 is on the way'],
  ['Use code SUMMER for 2500₮ off'],
  ['The code review of 2026 is done'],
  ['Call +1 202 555 0147 with your pin'],
  ['Verify the download: 1500 MB'],
  [`A code ${'was asked for a long time ago and '.repeat(3)}123456`],
  ['482913'],
  ['Your code for account 1234567890123'],
  ['Баркод 482913'],
  ['Your code costs $4829'],
])('is not seen in: %s', (text) => {
  expect(oneTimeCodeOf(text)).toBeUndefined();
});
