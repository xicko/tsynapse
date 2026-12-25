import { growthOf, surelyNotLinear } from '@/testing/growth-of';

import type { Block } from './blocks';
import { grown, type Growing } from './growing';
import { parseInline, plainTextOf } from './inline';
import * as parsing from './parse-blocks';

const { parseBlocks } = parsing;

const sample = `# What I *found*

The \`parser\` is **slow**, see [the page](https://x.test/a_(b) "Title") or https://x.test/c, and
![a picture](https://x.test/p.png). It is ***really*** ~~not~~ 2 * 3 = 6, snake_case, a[0] and <https://x.test>.

1. First
   - [x] done **well**
   - [ ] open
     > quoted *text*
2. Second

   \`\`\`go
   func main() {}
   \`\`\`
3. Third

| Name | Size |
| :--- | ---: |
| \`a\` | 1 |
| **b** | [2](https://x.test) |

> A quote
> - with a list
>
> \`\`\`
> code
> \`\`\`

Head: a | b

---

\`\`\`\`ts
const a = \`b\`;
\`\`\`
// still code
\`\`\`\`

- last [link](https://x.test/last)
`;

function shownIn(blocks: readonly Block[], last = true): string {
  return blocks
    .map((block, index) => {
      const isLast = last && index === blocks.length - 1;
      switch (block.kind) {
        case 'paragraph':
        case 'heading':
          return plainTextOf(parseInline(block.text, isLast));
        case 'code':
          return block.text;
        case 'quote':
          return shownIn(block.blocks, isLast);
        case 'list':
          return block.items
            .map((item, at) => shownIn(item.blocks, isLast && at === block.items.length - 1))
            .join('|');
        case 'table':
          return [block.header, ...block.rows.map(({ cells }) => cells)]
            .flat()
            .map((cell) => plainTextOf(parseInline(cell)))
            .join('|');
        case 'rule':
          return '---';
      }
    })
    .join('|')
    .trimEnd();
}

function kindsIn(blocks: readonly Block[], path = ''): readonly string[] {
  return blocks.flatMap((block, index) => {
    const at = `${path}/${index.toString()}`;
    const own = `${at} ${block.kind}`;
    if (block.kind === 'quote') return [own, ...kindsIn(block.blocks, at)];
    if (block.kind !== 'list') return [own];
    return [
      own,
      ...block.items.flatMap(({ done, blocks: inside }, item) => {
        const place = `${at}.${item.toString()}`;
        return [`${place} ${done === undefined ? 'item' : 'task'}`, ...kindsIn(inside, place)];
      }),
    ];
  });
}

describe('text that arrives piece by piece', () => {
  it.each([1, 2, 7, 40])('never takes back what it showed, %i characters at a time', (size) => {
    let state: Growing | undefined;
    let shown = '';
    let kinds: readonly string[] = [];
    for (let end = size; end < sample.length + size; end += size) {
      state = grown(state, sample.slice(0, end));
      const next = shownIn(state.blocks);
      expect({ end, starts: next.slice(0, shown.length) }).toEqual({ end, starts: shown });
      const nextKinds = kindsIn(state.blocks);
      expect(nextKinds).toEqual(expect.arrayContaining([...kinds]));
      expect(state.blocks).toEqual(grown(undefined, sample.slice(0, end)).blocks);
      shown = next;
      kinds = nextKinds;
    }
    expect(state?.blocks).toEqual(parseBlocks(sample));
  });

  it('keeps the finished blocks, so they are not drawn again', () => {
    let state = grown(undefined, 'one\n\ntwo\n\n- a');
    const [first, second] = state.blocks;
    for (const piece of ['\n- b', '\n\nlast', ' word', '\n\n```\ncode']) {
      state = grown(state, state.text + piece);
      expect(state.blocks[0]).toBe(first);
      expect(state.blocks[1]).toBe(second);
    }
    expect(state.blocks.map(({ kind }) => kind)).toEqual([
      'paragraph',
      'paragraph',
      'list',
      'paragraph',
      'code',
    ]);
  });

  it('starts again when the text is another one', () => {
    const state = grown(grown(undefined, 'one\n\ntwo'), 'three');
    expect(state.blocks).toEqual(parseBlocks('three'));
  });

  it.each([
    ['a line that may become a rule', 'text\n--', 'text'],
    ['a line that may become a list', 'text\n- ', 'text'],
    ['a box of a task', 'text\n- [ ] ', 'text'],
    ['a fence', 'text\n```t', 'text'],
    ['the head of a table', 'text\n| a | b |\n|--', 'text'],
    ['a row of a table', '|a|\n|-|\n|1', 'a'],
    ['a link', 'see [the page](https://x', 'see'],
    ['a picture', 'see ![the', 'see'],
    ['an address', 'see <https://x', 'see'],
    ['a mark', 'a **b*', 'a b'],
    ['half a character', 'a \ud83d', 'a'],
    ['the end of a fence', '```\ncode\n``', 'code'],
  ])('waits for the rest of %s', (_, text, shown) => {
    expect(shownIn(grown(undefined, text).blocks)).toBe(shown);
  });

  it.each([
    ['a bracket that no link follows', `a[0 ${'word '.repeat(80)}`],
    ['a bracket in code', '`a[0` and more'],
    ['a pattern with a star', 'use *.go files'],
    ['a line with a pipe', 'a | b'],
    ['a comparison', 'a < b'],
  ])('does not wait at %s', (_, text) => {
    expect(shownIn(grown(undefined, text).blocks)).toBe(text.replace(/`/g, '').trimEnd());
  });

  describe('reads no more than it has to when a piece arrives', () => {
    const one = `${sample}\n`;
    const size = 64 * 1024;
    const filled = (piece: string) => piece.repeat(Math.ceil(size / piece.length));

    function mostReadAtOnce(whole: string, piece: number): number {
      const read = jest.spyOn(parsing, 'parseBlocks');
      let most = 0;
      let state: Growing | undefined;
      for (let end = piece; end < whole.length; end += piece) {
        read.mockClear();
        state = grown(state, whole.slice(0, end));
        most = Math.max(
          most,
          read.mock.calls.reduce((sum, [text]) => sum + text.length, 0),
        );
      }
      read.mockRestore();
      return most;
    }

    it('only the end of a text with many blocks', () => {
      expect(mostReadAtOnce(filled(one), 100)).toBeLessThan(2 * (one.length + 100));
    });

    it.each([
      ['a list', '- **item** with `code` and [link](https://x.test)\n'],
      ['code', 'code\n'],
      ['a paragraph', 'word '],
    ])('one long block twice, %s', (_, piece) => {
      const start = piece === 'code\n' ? '```\n' : '';
      const whole = `${start}${filled(piece)}`;
      expect(mostReadAtOnce(whole, 4_000)).toBeLessThanOrEqual(2 * whole.length);
    });
  });

  it.each([
    '[a](',
    '![',
    '`',
    '`a``',
    '*',
    '* ',
    '<https://',
    '[a](b "',
    '| ',
    '\\',
    ' ',
    '(',
    '[',
    'word ',
    '- **item** with `code`\n',
    `${sample}\n`,
  ])('is not slowed down by a long text of %j', (piece) => {
    const growth = growthOf(64 * 1024, (size) => {
      const text = piece.repeat(Math.ceil(size / piece.length));
      const state = grown(grown(undefined, text), `${text}x`);
      expect(state.text).toHaveLength(text.length + 1);
    });
    expect(growth).toBeLessThan(surelyNotLinear);
  });
});
