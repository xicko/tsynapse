import { addressIn, changeOf, draftOf, namedIn, newServer, wishOf } from './server-draft';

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
  const typed = [
    'sftp://nas',
    '\\\\nas\\photos',
    'HTTPS://nas/dav',
    'http://nas',
    'ftp://nas',
    'nas',
  ];
  expect(typed.map(namedIn)).toEqual([
    { kind: 'sftp' },
    { kind: 'smb' },
    { kind: 'webdav', isEncrypted: true },
    { kind: 'webdav', isEncrypted: false },
    { kind: 'ftp' },
    undefined,
  ]);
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

test('a stored server fills the form, and what was emptied is taken away', () => {
  const draft = draftOf({
    id: 'server:1',
    kind: 'server',
    server: 'ftp',
    name: 'attic',
    state: 'ready',
    can: [],
    address: { host: '2001:db8::7', port: 2121, login: 'ada', folder: '/srv', isEncrypted: false },
  });
  expect(changeOf({ ...draft, login: '', port: undefined, folder: '' })).toEqual({
    server: 'ftp',
    host: '2001:db8::7',
    port: 0,
    login: '',
    folder: '',
    name: 'attic',
    isEncrypted: false,
  });
});
