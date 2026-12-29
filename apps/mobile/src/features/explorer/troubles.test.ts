import { ApiError } from '@tsynapse/api';

import { codeOf, toldLikeTheHub } from './troubles';

const refused = (code: string) => Object.assign(new Error('It is closed.'), { code });

test('a refusal of the phone reads like one of the hub', () => {
  const told = toldLikeTheHub(refused('explorer.bad_name'));
  expect(told).toBeInstanceOf(ApiError);
  expect(told).toMatchObject({ status: 422, message: 'This name is not possible here.' });
  expect(codeOf(told)).toBe('bad-name');
  expect(toldLikeTheHub(refused('explorer.denied'))).toMatchObject({ status: 403 });
});

test('another fault stays as it is', () => {
  const fault = refused('ERR_SOMETHING');
  expect(toldLikeTheHub(fault)).toBe(fault);
  expect(codeOf(fault)).toBeUndefined();
});
