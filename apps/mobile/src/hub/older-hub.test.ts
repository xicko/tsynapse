import { ApiError, type ErrorModel } from '@tsynapse/api';

import { hubTooOld } from './needs-update';
import { explainOlderHub } from './older-hub';
import { hasUnknownProperty } from './unknown-property';

function told(status: number, problem: Partial<ErrorModel>) {
  const error = new ApiError(status, { type: 'about:blank', ...problem });
  try {
    return explainOlderHub(error);
  } catch (thrown) {
    return thrown === error ? 'as it came' : (thrown as Error).message;
  }
}

test.each<[number, Partial<ErrorModel>]>([
  [404, { type: 'urn:tsynapse:unknown-route', detail: 'мэдэхгүй' }],
  [422, { type: 'urn:tsynapse:unknown-property', errors: [{ message: 'мэдэхгүй' }] }],
  [422, { type: 'urn:tsynapse:unknown-parameter', errors: [{ message: 'мэдэхгүй' }] }],
])('a hub that names what it does not know is told by its code (%i %o)', (status, problem) => {
  expect(told(status, problem)).toBe(hubTooOld);
});

test.each<[number, Partial<ErrorModel>]>([
  [404, { detail: 'no route for GET /api/v1/later' }],
  [404, { detail: 'No route for GET /api/v1/later' }],
  [422, { errors: [{ message: 'unexpected property' }] }],
  [422, { errors: [{ message: 'unknown query parameter' }] }],
])('an older hub is told by its words (%i %o)', (status, problem) => {
  expect(told(status, problem)).toBe(hubTooOld);
});

test('another refusal stays as it came', () => {
  expect(told(404, { detail: 'the session does not exist' })).toBe('as it came');
  expect(told(422, { errors: [{ message: 'expected a text' }] })).toBe('as it came');
  const parameter = { type: 'urn:tsynapse:unknown-parameter' };
  expect(hasUnknownProperty(new ApiError(422, parameter))).toBe(false);
});
