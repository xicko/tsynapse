import { effortName, effortsFor, fittingEffort } from './efforts';

const provider = {
  efforts: ['low', 'high'],
  models: [
    { id: 'opus', name: 'Opus', efforts: ['low', 'high', 'max'] },
    { id: 'haiku', name: 'Haiku' },
  ],
};

test('a model brings its own efforts, and an effort it does not know becomes its highest', () => {
  expect(effortsFor(provider, 'opus')).toEqual(['low', 'high', 'max']);
  expect(effortsFor(provider, 'haiku')).toEqual(['low', 'high']);
  expect(effortsFor(provider, '')).toEqual(['low', 'high']);
  expect(fittingEffort('max', ['low', 'high'])).toBe('high');
  expect(fittingEffort('low', ['low', 'high'])).toBe('low');
  expect(fittingEffort('', ['low', 'high'])).toBe('');
  expect(fittingEffort('max', [])).toBe('max');
});

test('an effort is written the way people read it', () => {
  expect(['low', 'xhigh'].map(effortName)).toEqual(['Low', 'Extra high']);
});
