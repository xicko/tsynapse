import { growthOf, surelyNotLinear } from '@/testing/growth-of';

import type { Block } from './blocks';
import { parseInline, type Span } from './inline';
import { parseBlocks } from './parse-blocks';

function spansIn(spans: readonly Span[]): string {
  return spans
    .map((span) => {
      if (!('spans' in span)) return span.kind === 'code' ? `‹${span.text}›` : span.text;
      const inside = spansIn(span.spans);
      return span.kind === 'link' ? `<${inside}→${span.target}>` : `${span.kind}(${inside})`;
    })
    .join('');
}

function outline(blocks: readonly Block[]): unknown {
  return blocks.map((block) => {
    switch (block.kind) {
      case 'paragraph':
        return block.text;
      case 'heading':
        return { [`h${block.level.toString()}`]: block.text };
      case 'code':
        return { code: block.text, in: block.language };
      case 'quote':
        return { quote: outline(block.blocks) };
      case 'list':
        return {
          list: block.items.map(({ done, blocks: inside }) =>
            done === undefined ? outline(inside) : { done, blocks: outline(inside) },
          ),
          ...(block.first === undefined ? {} : { from: block.first }),
        };
      case 'table':
        return { head: block.header, rows: block.rows.map(({ cells }) => cells) };
      case 'rule':
        return '---';
    }
  });
}

const outlined = (...lines: string[]) => outline(parseBlocks(lines.join('\n')));
const inline = (text: string) => spansIn(parseInline(text));

describe('blocks', () => {
  it('reads headings, paragraphs and rules', () => {
    expect(
      outlined('# One', '', 'two', 'three', '#### Four ##', '***', '#five', '', '#', '####### six'),
    ).toEqual([
      { h1: 'One' },
      'two\nthree',
      { h4: 'Four' },
      '---',
      '#five',
      { h1: '' },
      '####### six',
    ]);
  });

  it('keeps a line of dashes a rule, so a paragraph does not turn into a heading', () => {
    expect(outlined('text', '---', 'more')).toEqual(['text', '---', 'more']);
  });

  it('reads code between fences as it is', () => {
    expect(
      outlined('```ts', 'a', '', '  # b', '~~~', '```', '~~~~', '~~~', 'c', '~~~~~', '```sh'),
    ).toEqual([
      { code: 'a\n\n  # b\n~~~', in: 'ts' },
      { code: '~~~\nc', in: '' },
      { code: '', in: 'sh' },
    ]);
  });

  it('reads code that is indented', () => {
    expect(outlined('    one', '', '\ttwo', 'three')).toEqual([
      { code: 'one\n\ntwo', in: '' },
      'three',
    ]);
  });

  it('reads nested lists, tasks and the number of the first item', () => {
    expect(
      outlined('- a', '  - b', '    more', '- [x] c', '- [ ] d', '', '3. e', '4. f', '   - g'),
    ).toEqual([
      {
        list: [
          ['a', { list: [['b\nmore']] }],
          { done: true, blocks: ['c'] },
          { done: false, blocks: ['d'] },
        ],
      },
      { list: [['e'], ['f', { list: [['g']] }]], from: 3 },
    ]);
  });

  it('keeps code with little indentation in its item', () => {
    expect(outlined('1. Run', '   ```sh', '   make', 'x', '   ```', '2. Done')).toEqual([
      { list: [['Run', { code: 'make\nx', in: 'sh' }], ['Done']], from: 1 },
    ]);
  });

  it('does not take a number in a sentence for a list', () => {
    expect(outlined('It was in', '1984. Then', '- a')).toEqual([
      'It was in\n1984. Then',
      { list: [['a']] },
    ]);
  });

  it('reads quotes with blocks in them', () => {
    expect(outlined('> # a', '> - b', '>', '> > c', 'd')).toEqual([
      { quote: [{ h1: 'a' }, { list: [['b']] }, { quote: ['c'] }] },
      'd',
    ]);
  });

  it('reads tables with too few and too many cells', () => {
    expect(
      outlined('Look:', '| a | b |', '|---|:-:|', '| 1 |', '| 2 | `x\\|y` | 3 |', '', 'end'),
    ).toEqual([
      'Look:',
      {
        head: ['a', 'b'],
        rows: [
          ['1', ''],
          ['2', '`x|y`'],
        ],
      },
      'end',
    ]);
    const [table] = parseBlocks('a | b | c\n:-- | --: | :-:');
    expect(table).toMatchObject({ alignments: ['left', 'right', 'center'] });
  });

  it('says where each block starts and what it was made of', () => {
    const text = '# a\n\nb\nc\n\n- d\n- e\n\n```\nf\n```\n| g |\n|---|\n| h |\n';
    for (const { start, source } of parseBlocks(text)) {
      expect(text.slice(start, start + source.length)).toBe(source);
    }
  });
});

describe('inline text', () => {
  it.each([
    ['a **b** *c* _d_ ~~e~~ `f`', 'a strong(b) emphasis(c) emphasis(d) deleted(e) ‹f›'],
    ['***a** b*', 'emphasis(strong(a) b)'],
    ['**a *b* c**', 'strong(a emphasis(b) c)'],
    ['snake_case_name 2 * 3 * 4 __init__.py', 'snake_case_name 2 * 3 * 4 strong(init).py'],
    ['~1 and ~2~', '~1 and ~2~'],
    ['`` a`b `` and ` ` and `c', '‹a`b› and ‹ › and `c'],
    ['`**a**` **`b`**', '‹**a**› strong(‹b›)'],
    ['\\*a\\* \\`b\\` \\c', '*a* `b` \\c'],
    ['**a', '**a'],
    ['**', '**'],
    ['&lt; &#x6a;', '&lt; &#x6a;'],
    ['<b onclick="x">a</b><!-- c -->', '<b onclick="x">a</b><!-- c -->'],
  ])('reads %s', (text, expected) => {
    expect(inline(text)).toBe(expected);
  });

  it.each([
    ['[a **b**](https://x.test/y "title")', '<a strong(b)→https://x.test/y>'],
    ['[a](<https://x.test/y>)', '<a→https://x.test/y>'],
    ['[a](https://x.test/b_(c))', '<a→https://x.test/b_(c)>'],
    [
      'see https://x.test/a_b_c, or (https://y.test).',
      'see <https://x.test/a_b_c→https://x.test/a_b_c>, or (<https://y.test→https://y.test>).',
    ],
    [
      '<https://x.test> <mailto:a@x.test>',
      '<https://x.test→https://x.test> <mailto:a@x.test→mailto:a@x.test>',
    ],
    ['![A cat](https://x.test/cat.png)', '<Picture: A cat→https://x.test/cat.png>'],
    ['![](https://x.test/cat.png)', '<Picture→https://x.test/cat.png>'],
    ['[](https://x.test)', '<https://x.test→https://x.test>'],
    ['[https://good.test](https://evil.test)', '<https://good.test→https://evil.test>'],
    ['[a [b](https://x.test)](https://y.test)', '<a [b](https://x.test)→https://y.test>'],
    ['[a][b] [c]', '[a][b] [c]'],
  ])('finds the link in %s', (text, expected) => {
    expect(inline(text)).toBe(expected);
  });

  it.each([
    'javascript:alert(1)',
    'JavaScript:alert(1)',
    'data:text/html,hi',
    'file:///etc/passwd',
    'tsynapse://pair?code=1',
    'intent://x#Intent;end',
    'tel:123',
    '//x.test',
    '/etc/passwd',
    'https:x.test',
    'https://',
    'https:///x.test',
    'https://good.test@evil.test',
    'https://good.test\\@evil.test',
    'https://good.test%2eevil.test',
    'https://x.test/\u202egnp.exe',
    'https://x\u200b.test',
    'mailto:',
  ])('makes no link to %s, and shows where it wanted to go', (target) => {
    const spans = [...parseInline(`[a](${target})`), ...parseInline(`<${target}>`)];
    const targets = spans.flatMap((span) => (span.kind === 'link' ? [span.target] : []));
    expect(targets).not.toContain(target);
    expect(inline(`[a](${target})`)).toBe(`a (${target})`);
  });
});

it('knows a link to a device, and nothing else of the app', () => {
  const inside = (text: string) =>
    parseInline(text).flatMap((span) => (span.kind === 'device' ? [span.device] : []));
  expect(inside('Look at [it](tsynapse://devices/nHere1CNTRL).')).toEqual(['nHere1CNTRL']);
  expect(inside('**[it](tsynapse://devices/work-desk)**')).toEqual([]);
  expect(inline('**[it](tsynapse://devices/work-desk)**')).toBe('strong(device(it))');
  expect(inline('[](tsynapse://devices/work-desk)')).toBe('device(work-desk)');
  for (const target of [
    'tsynapse://devices/',
    'tsynapse://devices/a/b',
    'tsynapse://devices/a?b=c',
    'tsynapse://devices/a%20b',
    'tsynapse://settings/agents',
    `tsynapse://devices/${'a'.repeat(65)}`,
  ]) {
    expect(inline(`[a](${target})`)).toBe(`a (${target})`);
  }
  expect(inline('![a](tsynapse://devices/mac)')).toBe('Picture: a (tsynapse://devices/mac)');
});

it('leaves a link alone that is too long for the question about it', () => {
  const target = `https://x.test/${'a'.repeat(600)}`;
  for (const text of [target, `<${target}>`, `[a](${target})`, `[a](<${target}>)`]) {
    expect(inline(text)).toBe(text);
  }
});

describe('hostile text', () => {
  const size = 64 * 1024;
  const pieces = [
    ...Array.from('*_~`[]()<>|#-+>\\ !\t\n&x1.h'),
    ...[
      '[a](',
      '![',
      '](',
      '*a ',
      ' a*',
      '_a ',
      'a* _b ',
      '**a ',
      '`a``',
      '> ',
      '- ',
      '1. ',
      '> - ',
    ],
    ...[
      '| a ',
      '|-',
      'a|b\n-|-\n',
      '- a\n',
      '```\n',
      '~~~',
      'https://',
      'https://a)',
      '<https://',
      '\u202e',
    ],
    ...[
      '[a](b "',
      '[a](https://x.test) ',
      '- [ ] ',
      '    ',
      '\ud83d',
      '*[',
      '__a__',
      '# a\n',
      '**a** ',
    ],
  ];

  function readsAll(blocks: readonly Block[]): void {
    for (const block of blocks) {
      if (block.kind === 'paragraph' || block.kind === 'heading') parseInline(block.text, true);
      if (block.kind === 'quote') readsAll(block.blocks);
      if (block.kind === 'list') for (const item of block.items) readsAll(item.blocks);
      if (block.kind === 'table') {
        for (const { cells } of block.rows) for (const cell of cells) parseInline(cell);
      }
    }
  }

  it.each(pieces)('takes no more time for each character of a long text of %j', (piece) => {
    const growth = growthOf(size, (length) => {
      const text = piece.repeat(Math.ceil(length / piece.length));
      for (const candidate of [text, `${text}x`, `x${text}`, `${text}\n${text.slice(0, 100)}`]) {
        readsAll(parseBlocks(candidate));
      }
    });
    expect(growth).toBeLessThan(surelyNotLinear);
  });

  it('stops nesting at a depth that a phone can draw', () => {
    const depth = (blocks: readonly Block[]): number =>
      Math.max(
        0,
        ...blocks.map((block) => {
          if (block.kind === 'quote') return 1 + depth(block.blocks);
          if (block.kind === 'list')
            return 1 + Math.max(...block.items.map((item) => depth(item.blocks)));
          return 1;
        }),
      );
    for (const mark of ['> ', '- ', '1. ', '> - ']) {
      const blocks = parseBlocks(`${mark.repeat(10_000)}end`);
      expect(depth(blocks)).toBeLessThanOrEqual(9);
      expect(JSON.stringify(blocks)).toContain('end');
    }
    const spanDepth = (spans: readonly Span[]): number =>
      Math.max(0, ...spans.map((span) => ('spans' in span ? 1 + spanDepth(span.spans) : 0)));
    expect(spanDepth(parseInline(`${'*a '.repeat(5_000)}${' b*'.repeat(5_000)}`))).toBeLessThan(8);
  });

  it('loses no word of a text that is broken in every way', () => {
    const words = '**a *b `c [d](e ~~f | g <h> \\i "j" ![k] ](l) *_m';
    const shown = spansIn(parseInline(words)).replace(/[^a-m]/g, '');
    expect(shown).toBe('abcdefghijklm');
  });
});
