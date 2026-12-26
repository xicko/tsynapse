import { readList, withoutBrokenLines, withWords } from './read-list';

const line = '-'.repeat(72);
const list = `MIT License

Copyright (c) 2026 somebody

# Work of others

A table.

${line}
react 19.3.0 (MIT) https://www.npmjs.com/package/react/v/19.3.0
@babel/runtime 7.29.0 (MIT) https://www.npmjs.com/package/@babel/runtime/v/7.29.0

Permission is hereby granted

${'-'.repeat(40)}
and more

${line}
unicode-ident 1.0.18 ((MIT OR Apache-2.0) AND Unicode-3.0) https://crates.io/crates/unicode-ident/1.0.18

UNICODE LICENSE

${line}
Go 1.27.5 https://go.dev
react 19.3.0 (MIT) https://www.npmjs.com/package/react/v/19.3.0

Another text
`;

test('each library stands once, with its terms, its page and all of its texts', () => {
  const [own, ...libraries] = readList(list);
  expect(own).toMatchObject({ name: 'tsynapse', terms: 'MIT' });
  expect(own?.texts).toEqual([expect.stringMatching(/^MIT License[\s\S]+A table\.$/)]);
  expect(libraries.map(({ name }) => name)).toEqual([
    '@babel/runtime 7.29.0',
    'Go 1.27.5',
    'react 19.3.0',
    'unicode-ident 1.0.18',
  ]);
  expect(libraries[1]).toEqual({
    name: 'Go 1.27.5',
    terms: undefined,
    source: 'https://go.dev',
    texts: ['Another text'],
  });
  expect(libraries[2]?.texts).toEqual([
    `Permission is hereby granted\n\n${'-'.repeat(40)}\nand more`,
    'Another text',
  ]);
  expect(libraries[3]?.terms).toBe('(MIT OR Apache-2.0) AND Unicode-3.0');
});

test('a list without libraries has only the license of tsynapse', () => {
  expect(readList('tsynapse is under the MIT license.\n')).toEqual([
    {
      name: 'tsynapse',
      terms: 'MIT',
      source: undefined,
      texts: ['tsynapse is under the MIT license.'],
    },
  ]);
});

test('words are looked for in the name and the license', () => {
  const libraries = readList(list);
  const found = (words: string) => withWords(libraries, words).map(({ name }) => name);
  expect(found('unicode')).toEqual(['unicode-ident 1.0.18']);
  expect(found('mit REACT')).toEqual(['react 19.3.0']);
  expect(found(' ')).toHaveLength(5);
  expect(found('gpl')).toEqual([]);
});

test('a sentence that was broken for a wide screen is whole, and everything else stays', () => {
  const sentence = 'Permission is hereby granted, free of charge, to any person';
  const holder = 'Copyright (c) 2026 Somebody with a very long name and an address';
  const text = `${holder}\n${holder}\n\n${sentence}\nobtaining a copy\nof it:\n\n  1. ${sentence}\n  2. ${sentence}\n- ${sentence}\n- last`;
  expect(withoutBrokenLines(text)).toBe(
    text.replace(`${sentence}\nobtaining`, `${sentence} obtaining`),
  );
});
