import { ApiError } from '@tsynapse/api';

import { failureMessage, fieldErrors, isUnreachable, isWorthRetrying } from './failure';
import { UnreachableError } from './hub-fetch';

const problem = (status: number) =>
  new ApiError(status, { type: 'about:blank', status, detail: 'said the hub' });

test('field errors land on the field the hub names, first message first', () => {
  const error = new ApiError(422, {
    type: 'about:blank',
    errors: [
      { location: 'body.schedule', message: 'is not a cron line' },
      { location: 'body.schedule', message: 'is too long' },
      { location: 'body.targets[0].path', message: 'is empty' },
      { location: 'query.limit', message: 'is too big' },
      { message: 'no place' },
    ],
  });
  expect(fieldErrors(error)).toEqual({
    schedule: 'is not a cron line',
    'targets[0].path': 'is empty',
    'query.limit': 'is too big',
  });
});

test('other failures have no field errors', () => {
  expect(fieldErrors(new Error('boom'))).toEqual({});
  expect(fieldErrors(new ApiError(500, undefined))).toEqual({});
});

test('the message is the one the hub sent, never an internal one', () => {
  expect(failureMessage(problem(409))).toBe('said the hub');
  expect(failureMessage(new UnreachableError('GET', new Error('ECONNREFUSED')))).toBe(
    'The hub did not answer.',
  );
  expect(failureMessage(new SyntaxError('Unexpected token <'))).not.toMatch(/token/);
});

test.each([
  [400, false],
  [403, false],
  [500, false],
  [501, false],
  [502, true],
  [503, true],
  [504, true],
])('status %i is retried: %s', (status, expected) => {
  expect(isWorthRetrying(problem(status))).toBe(expected);
});

test('an unreachable hub is retried', () => {
  const error = new UnreachableError('GET', new Error());
  expect(isUnreachable(error)).toBe(true);
  expect(isWorthRetrying(error)).toBe(true);
});
