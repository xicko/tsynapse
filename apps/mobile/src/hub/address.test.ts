import { isLoopback, parseHubAddress } from './address';

test.each([
  ['hub', 'http://hub:7420'],
  ['  hub  ', 'http://hub:7420'],
  ['hub:8080', 'http://hub:8080'],
  ['hub:80', 'http://hub'],
  ['HUB.Example.test', 'http://hub.example.test:7420'],
  ['192.0.2.7', 'http://192.0.2.7:7420'],
  ['2001:db8::7', 'http://[2001:db8::7]:7420'],
  ['[2001:db8::7]:8080', 'http://[2001:db8::7]:8080'],
  ['hub/devices?tab=1#top', 'http://hub:7420'],
  ['http://hub', 'http://hub'],
  ['https://hub.example.test', 'https://hub.example.test'],
  ['https://hub.example.test:8443/devices/', 'https://hub.example.test:8443'],
  ['HTTP://hub:7420/', 'http://hub:7420'],
])('%j becomes %s', (input, url) => {
  expect(parseHubAddress(input).url).toBe(url);
});

test.each([
  ['', /Enter the address/],
  ['   ', /Enter the address/],
  ['ftp://hub', /http/],
  ['javascript://alert(1)', /http/],
  ['http://', /not an address/],
  ['hub name', /not an address/],
  ['hub:99999', /not an address/],
  ['http://user:secret@hub', /password/],
  ['user@hub', /password/],
])('%j is refused', (input, problem) => {
  const parsed = parseHubAddress(input);
  expect(parsed.url).toBeUndefined();
  expect(parsed.problem).toMatch(problem);
});

test.each([
  ['http://127.0.0.1:7420', true],
  ['http://localhost:7420', true],
  ['http://[::1]:7420', true],
  ['http://hub:7420', false],
])('%s on loopback: %s', (hubUrl, expected) => {
  expect(isLoopback(hubUrl)).toBe(expected);
});
