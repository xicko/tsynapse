import { addressIn, kindIn, newServer, wishOf } from './server-draft';

test.each([
  ['nas', { host: 'nas' }],
  [' 192.0.2.7 ', { host: '192.0.2.7' }],
  ['nas:2222', { host: 'nas', port: 2222 }],
  [
    'sftp://ada@nas:2222/srv/files',
    { host: 'nas', login: 'ada', port: 2222, folder: '/srv/files' },
  ],
  ['smb://ada:secret@nas/', { host: 'nas', login: 'ada' }],
  ['\\\\nas\\photos\\2026', { host: 'nas', folder: '/photos/2026' }],
  ['2001:db8::7', { host: '2001:db8::7' }],
  ['[2001:db8::7]:22', { host: '[2001:db8::7]', port: 22 }],
])('%s is read in its parts', (typed, parts) => {
  expect(addressIn(typed)).toEqual(parts);
});

test('an address can name the kind', () => {
  expect(['sftp://nas', '\\\\nas\\photos', 'nas'].map(kindIn)).toEqual(['sftp', 'smb', undefined]);
});

test('what was typed in its own field counts more than the address', () => {
  const draft = { ...newServer, address: 'ada@nas:22/srv', login: ' bob ', port: 23 };
  expect(wishOf(draft)).toEqual({
    server: 'smb',
    host: 'nas',
    login: 'bob',
    port: 23,
    folder: '/srv',
  });
});
