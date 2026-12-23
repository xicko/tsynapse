import { folderName, policies, policyInShort, providerName } from './names';

test.each([
  ['/home/me/projects/shop', 'shop'],
  ['/home/me/projects/shop/', 'shop'],
  ['C:\\Users\\me\\game', 'game'],
  ['/', '/'],
  ['/home/me/\u202Egnp', '\\u{202E}gnp'],
])('the folder %j is called %j', (directory, name) => {
  expect(folderName(directory)).toBe(name);
});

test('an unknown agent goes by its own name', () => {
  expect(providerName('codex')).toBe('Codex');
  expect(providerName('another')).toBe('another');
});

test('asking is the first choice of what an agent may do', () => {
  expect(policies[0].value).toBe('ask');
  expect(policyInShort('read_only')).toBe('only reads');
});
