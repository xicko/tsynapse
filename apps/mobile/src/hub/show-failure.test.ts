import { ApiError } from '@tsynapse/api';

import { UnreachableError } from './hub-fetch';
import { failureLook } from './show-failure';

const refused = new ApiError(409, { type: 'about:blank', detail: 'it is off' });
const lost = new UnreachableError('The hub did not answer', undefined);

test.each([
  ['the hub refused', refused, 'Not confirmed', { title: 'Not sent', tone: 'error' }],
  ['the answer got lost', lost, 'Not confirmed', { title: 'Not confirmed', tone: 'warning' }],
  ['nothing was changed', lost, undefined, { title: 'Not sent', tone: 'error' }],
] as const)('a message is red only when it surely failed: %s', (_, error, unsure, look) => {
  expect(failureLook('Not sent', error, unsure)).toEqual(look);
});
