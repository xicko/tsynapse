export type RollingPart = { readonly text: string; readonly look?: string };

export type RollingBy = 'words' | 'phrases';

type Piece = RollingPart & { readonly place?: number };

export type Token = RollingPart & { readonly key: string; readonly stays: number | undefined };

export type Roll = {
  readonly before: readonly Token[];
  readonly after: readonly Token[];
  readonly falls: boolean;
};

const splitters = { words: /\d+|[^\d\s]+|\s+/g, phrases: / · |(?:(?! · ).)+/gs } as const;

function digitsOf(number: string): readonly Piece[] {
  return Array.from(number, (text, index) => ({ text, place: number.length - index }));
}

function piecesOf(parts: readonly RollingPart[], by: RollingBy): readonly Piece[] {
  return parts.flatMap(({ text, ...rest }) =>
    (text.match(splitters[by]) ?? []).flatMap((piece) =>
      (by === 'words' && /^\d/.test(piece) ? digitsOf(piece) : [{ text: piece }]).map((one) => ({
        ...rest,
        ...one,
      })),
    ),
  );
}

export function textOf(parts: readonly RollingPart[]): string {
  return parts.map(({ text }) => text).join('');
}

function isSame(one: Piece | undefined, other: Piece | undefined): boolean {
  return one?.text === other?.text && one?.look === other?.look && one?.place === other?.place;
}

function commonLengths(before: readonly Piece[], after: readonly Piece[]) {
  const lengths = Array.from({ length: before.length + 1 }, () =>
    Array.from({ length: after.length + 1 }, () => 0),
  );
  const at = (old: number, now: number) => lengths[old]?.[now] ?? 0;
  for (let old = before.length - 1; old >= 0; old -= 1) {
    for (let now = after.length - 1; now >= 0; now -= 1) {
      lengths[old]?.splice(
        now,
        1,
        isSame(before[old], after[now])
          ? 1 + at(old + 1, now + 1)
          : Math.max(at(old + 1, now), at(old, now + 1)),
      );
    }
  }
  return at;
}

function numbersIn(text: string): readonly number[] {
  return (text.match(/\d+/g) ?? []).map(Number);
}

function fallsBetween(before: string, after: string): boolean {
  const next = numbersIn(after);
  const [was = 0, is = 0] =
    numbersIn(before)
      .map((number, index) => [number, next[index] ?? number] as const)
      .find(([number, other]) => number !== other) ?? [];
  return is < was;
}

class TokenLine {
  readonly tokens: Token[] = [];
  private stayed = 0;
  private isBroken = true;

  constructor(private readonly joins: boolean) {}

  add(kind: 'stays' | 'goes' | 'comes', { text, look }: Piece) {
    const last = this.tokens.at(-1);
    const isAlike = last?.look === look && (last?.stays !== undefined) === (kind === 'stays');
    if (last && this.joins && isAlike && !this.isBroken) {
      this.tokens.splice(-1, 1, { ...last, text: last.text + text });
      return;
    }
    this.isBroken = false;
    this.tokens.push({
      ...(look === undefined ? {} : { look }),
      text,
      key: `${kind} ${this.tokens.length}`,
      stays: kind === 'stays' ? this.stayed++ : undefined,
    });
  }

  break() {
    this.isBroken = true;
  }
}

type RollingRule = { readonly by: RollingBy; readonly joins: boolean };

export function rollBetween(
  from: readonly RollingPart[],
  to: readonly RollingPart[],
  { by, joins }: RollingRule,
): Roll {
  const [was, is] = [piecesOf(from, by), piecesOf(to, by)];
  const common = commonLengths(was, is);
  const before = new TokenLine(joins);
  const after = new TokenLine(joins);
  for (let old = 0, now = 0; old < was.length || now < is.length;) {
    const [gone, come] = [was[old], is[now]];
    if (gone && come && isSame(gone, come)) {
      before.add('stays', gone);
      after.add('stays', come);
      old += 1;
      now += 1;
    } else if (gone && (!come || common(old + 1, now) >= common(old, now + 1))) {
      before.add('goes', gone);
      after.break();
      old += 1;
    } else if (come) {
      after.add('comes', come);
      before.break();
      now += 1;
    }
  }
  return {
    before: before.tokens,
    after: after.tokens,
    falls: fallsBetween(textOf(from), textOf(to)),
  };
}

export function wordsOf(tokens: readonly Token[]): readonly (readonly Token[])[] {
  const words: Token[][] = [[]];
  for (const token of tokens) {
    if (/^\s+$/.test(token.text)) words.push([]);
    else words.at(-1)?.push(token);
  }
  return words.filter((word) => word.length > 0);
}
