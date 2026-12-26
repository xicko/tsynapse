export const amounts = ['small', 'usual', 'lots', 'breaking'] as const;

export type Amount = (typeof amounts)[number];

export type MockItem = {
  readonly key: string;
  readonly title: string;
  readonly detail: string | undefined;
};

export type MockData = {
  readonly labels: readonly string[];
  readonly items: readonly MockItem[];
  readonly line: string;
  readonly text: string;
  readonly address: string;
  readonly problem: string;
  readonly count: number;
  readonly share: number;
  readonly picture: string | undefined;
};

const smallPicture =
  'data:image/svg+xml;utf8,<svg xmlns="http://www.w3.org/2000/svg" width="80" height="60"><rect width="80" height="60" fill="teal"/></svg>';

const longAddress = 'bartholomew.fitzgerald@northwind-industries-holdings.example.com';
const longLink =
  'https://example.com/workspaces/acme/projects/q3-launch/docs/9f8e7d6c5b4a?tab=comments&filter=unresolved';

function numbered(pairs: readonly (readonly [title: string, detail?: string])[]) {
  return pairs.map(([title, detail], index) => ({ key: String(index), title, detail }));
}

const devices = ['Desk', 'Laptop', 'Attic', 'Kitchen tablet', 'Server', 'Pocket', 'Old notebook'];
const places = ['Windows 11', 'macOS 27', 'Ubuntu 26.04', 'Android 17'];

const manyItems = Array.from({ length: 40 }, (_, index): MockItem => ({
  key: String(index),
  title: `${devices[index % devices.length] ?? 'Desk'} ${index + 1}`,
  detail: `${places[index % places.length] ?? 'Linux'} · seen ${index + 1} minutes ago`,
}));

const paragraph =
  'The backup of last night is complete and was read again. It has the notes, the files and the settings of all computers.';

const mockData: Readonly<Record<Amount, MockData>> = {
  small: {
    labels: ['OK'],
    items: numbered([['Desk']]),
    line: 'Saved',
    text: 'All is well.',
    address: 'jo@example.com',
    problem: 'Not saved.',
    count: 1,
    share: 0.02,
    picture: undefined,
  },
  usual: {
    labels: ['Save changes', 'Open the page', 'Not now'],
    items: numbered([
      ['Desk', 'Windows 11 · online'],
      ['Laptop', 'macOS 27 · seen 5 minutes ago'],
      ['Server', 'Ubuntu 26.04 · online'],
    ]),
    line: 'The backup of last night is complete',
    text: paragraph,
    address: 'sam.lee@example.com',
    problem: 'The hub did not answer. Try again in a minute.',
    count: 12,
    share: 0.42,
    picture: smallPicture,
  },
  lots: {
    labels: [
      'Save changes',
      'Open the page',
      'Copy the address',
      'Send to a computer',
      'Turn off for an hour',
      'Show what changed',
      'Delete',
      'Not now',
    ],
    items: manyItems,
    line: 'The backup of last night is complete, and 1,284 files were read again and compared',
    text: Array.from({ length: 6 }, () => paragraph).join(' '),
    address: 'first.last+billing-notifications@example.com',
    problem: `The hub did not answer for 30 seconds. ${paragraph}`,
    count: 1_284,
    share: 0.97,
    picture: smallPicture,
  },
  breaking: {
    labels: [
      'Benachrichtigungseinstellungen',
      'Paramètres de confidentialité et de sécurité',
      'J',
      '',
      'إعدادات الإشعارات',
      '设置',
      '👩🏽‍💻 Đặng',
      '<b>Save</b> &amp; close',
    ],
    items: numbered([
      ['Aleksandra Wiśniewska-Kowalczyk’s MacBook Pro of the design department', longAddress],
      [longAddress, 'Q3 Board Deck — FINAL (revised) v12 [approved by legal].pdf'],
      ['J', 'J'],
      ['', undefined],
      ['نور الهدى عبد الرحمن', 'الاتصال بالخادم مفقود منذ 5 دقائق'],
      ['王秀英', '最后一次备份已完成'],
      ['Đặng Thị Ngọc Hân', 'ÅÄÖ ẤẦẨ ฏูฎ็'],
      ['👩🏽‍💻 Priya 🦊🦊🦊', '🎉'],
      ['  Sam   Lee ', 'Line one\nLine two'],
      ['<script>alert(1)</script>', '**bold** &amp; {{name}}'],
      ['IMG_20260914_183022_HDR_portrait_edited_edited_edited_final.HEIC', longLink],
      ['Untitled', '0'],
    ]),
    line: `Invitation for ${longAddress} expired 1,284 days ago`,
    text: `${longLink}\n\nنور الهدى wrote: ${paragraph} ${longAddress} 王秀英最后一次备份已完成👩🏽‍💻`,
    address: longAddress,
    problem: `TypeError: Cannot read properties of undefined (reading '${longAddress}')`,
    count: 12_345_678,
    share: 1.42,
    picture: 'data:image/png;base64,AAAA',
  },
};

export const dataFor = (amount: Amount): MockData => mockData[amount];
