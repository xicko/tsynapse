import { systemOfThisBrowser } from './add-computer';

test.each([
  ['Mozilla/5.0 (Windows NT 10.0; Win64; x64)', 'windows'],
  ['Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)', 'unix'],
  ['Mozilla/5.0 (X11; Linux x86_64)', 'unix'],
])('begins with the system of the browser: %s', (agent, system) => {
  jest.spyOn(navigator, 'userAgent', 'get').mockReturnValue(agent);
  expect(systemOfThisBrowser()).toBe(system);
});
