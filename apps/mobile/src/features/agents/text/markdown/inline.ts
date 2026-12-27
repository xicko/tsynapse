import { t } from '@lingui/core/macro';

import { barePageAt, isPathOfAPage, namesAPage, startsAPath } from '../../pages/page-address';
import { siteAt } from '../../sites/site-address';

import { bareTargetAt, deviceIn, isOpenable, longestTarget } from './link-targets';

export type Span =
  | { readonly kind: 'text' | 'code'; readonly text: string }
  | { readonly kind: 'strong' | 'emphasis' | 'deleted'; readonly spans: readonly Span[] }
  | { readonly kind: 'link'; readonly target: string; readonly spans: readonly Span[] }
  | { readonly kind: 'device'; readonly device: string; readonly spans: readonly Span[] }
  | { readonly kind: 'page'; readonly address: string; readonly spans: readonly Span[] };

type Opener = {
  readonly mark: string;
  readonly at: number;
  readonly isSure: boolean;
  length: number;
};

const deepest = 6;
const mostSpans = 2_000;
const escapable = /[!-/:-@[-`{-~]/;
const isSpace = (character: string) => character === '' || /\s/.test(character);
const continuesAnAddress = /[\p{L}\p{N}/\\.~:@#%&?=+-]/u;
const isPunctuation = (character: string) => /[\p{P}\p{S}]/u.test(character);

function runLength(text: string, from: number): number {
  let end = from;
  while (text[end] === text[from]) end += 1;
  return end - from;
}

class CodeEnds {
  private readonly places = new Map<number, number[]>();

  constructor(text: string) {
    for (let at = text.indexOf('`'); at !== -1;) {
      const length = runLength(text, at);
      const known = this.places.get(length);
      if (known) known.push(at);
      else this.places.set(length, [at]);
      at = text.indexOf('`', at + length);
    }
    for (const places of this.places.values()) places.reverse();
  }

  after(from: number, length: number): number | undefined {
    const places = this.places.get(length);
    while (places && (places.at(-1) ?? from) < from) places.pop();
    return places?.at(-1);
  }
}

function matchingBrackets(text: string): ReadonlyMap<number, number> {
  const ends = new Map<number, number>();
  const open: number[] = [];
  for (let at = 0; at < text.length; at += 1) {
    const character = text[at];
    if (character === '\\') at += 1;
    else if (character === '[') open.push(at);
    else if (character === ']') {
      const start = open.pop();
      if (start !== undefined) ends.set(start, at);
    }
  }
  return ends;
}

type Destination = { readonly target: string; readonly end: number };

function titleEnd(text: string, from: number): number | undefined {
  let at = from;
  while (at < text.length && isSpace(text[at] ?? '')) at += 1;
  const quote = text[at];
  if (quote === ')') return at;
  if (at === from || (quote !== '"' && quote !== "'")) return undefined;
  const end = text.slice(at + 1, at + 1 + longestTarget).indexOf(`${quote})`);
  return end === -1 ? undefined : at + end + 2;
}

function wrappedEnd(text: string, start: number): number | undefined {
  const last = Math.min(text.length - 1, start + longestTarget);
  for (let at = start; at <= last; at += 1) {
    if (text[at] === '>') return at;
    if (text[at] === '\n') return undefined;
  }
  return undefined;
}

function bareEnd(text: string, start: number): number {
  const last = Math.min(text.length, start + longestTarget);
  let depth = 0;
  for (let at = start; at < last; at += 1) {
    const character = text[at] ?? '';
    if (isSpace(character)) return at;
    if (character === ')' && depth === 0) return at;
    if (character === '(') depth += 1;
    if (character === ')') depth -= 1;
  }
  return last;
}

export function destinationAt(text: string, from: number): Destination | undefined {
  const isWrapped = text[from] === '<';
  const start = isWrapped ? from + 1 : from;
  const targetEnd = isWrapped ? wrappedEnd(text, start) : bareEnd(text, start);
  if (targetEnd === undefined) return undefined;
  const end = titleEnd(text, isWrapped ? targetEnd + 1 : targetEnd);
  return end === undefined ? undefined : { target: text.slice(start, targetEnd), end };
}

class InlineReader {
  private readonly out: Span[] = [];
  private readonly depths: number[] = [];
  private readonly openers: Opener[] = [];
  private readonly waiting = new Map<string, number>();
  private readonly codeEnds: CodeEnds;
  private brackets: ReadonlyMap<number, number> | undefined;
  private plainFrom = 0;
  private at = 0;
  private steps: number;

  constructor(
    private readonly text: string,
    private readonly isUnfinished: boolean,
    private readonly isInLink: boolean,
  ) {
    this.codeEnds = new CodeEnds(text);
    this.steps = 4 * text.length + 4 * longestTarget;
  }

  read(): readonly Span[] {
    while (this.at < this.text.length && this.out.length < mostSpans) this.step();
    this.at = this.text.length;
    this.flush();
    if (this.isUnfinished) this.closeWhatIsOpen();
    return merged(this.out);
  }

  private step() {
    const character = this.text[this.at] ?? '';
    if (character === '\\') this.readEscape();
    else if (character === '`') this.readCode();
    else if ('f/~'.includes(character) && this.readPage()) return;
    else if ('*_~'.includes(character)) this.readMarks(character);
    else if ('!['.includes(character)) this.readLink();
    else if (character === '<') this.readWrappedAddress();
    else if (character === 'h') this.readAddress();
    else this.at += 1;
  }

  private push(span: Span, depth = 0) {
    this.out.push(span);
    this.depths.push(depth);
  }

  private flush(next = this.at) {
    if (this.at > this.plainFrom) {
      this.push({ kind: 'text', text: this.text.slice(this.plainFrom, this.at) });
    }
    this.at = next;
    this.plainFrom = next;
  }

  private readEscape() {
    const next = this.text[this.at + 1];
    if (next === undefined || !escapable.test(next)) {
      this.at += 1;
      return;
    }
    this.flush(this.at + 1);
    this.at += 1;
  }

  private readCode() {
    const length = runLength(this.text, this.at);
    const start = this.at + length;
    const found = this.codeEnds.after(start, length);
    if (found === undefined && (!this.isUnfinished || start === this.text.length)) {
      this.at = start;
      return;
    }
    const end = found ?? this.text.length;
    const inside = this.text.slice(start, end).replace(/\n/g, ' ');
    const isPadded = inside.startsWith(' ') && inside.endsWith(' ') && inside.trim() !== '';
    this.flush(found === undefined ? end : end + length);
    const code = isPadded ? inside.slice(1, -1) : inside;
    const shown: Span = { kind: 'code', text: code };
    if (!this.isInLink && found !== undefined && siteAt(code)) {
      this.push({ kind: 'link', target: code, spans: [shown] }, 1);
    } else {
      this.pushPage(code, shown, !this.isInLink && isPathOfAPage(code));
    }
  }

  private pushPage(address: string, shown: Span, isPage = true) {
    if (isPage) this.push({ kind: 'page', address, spans: [shown] }, 1);
    else this.push(shown);
  }

  private readPage(): boolean {
    const before = this.text[this.at - 1] ?? '';
    if (this.isInLink || this.steps <= 0 || continuesAnAddress.test(before)) return false;
    if (!startsAPath(this.text, this.at)) return false;
    const address = barePageAt(this.text, this.at);
    this.steps -= address?.length ?? longestTarget;
    if (address === undefined) return false;
    this.flush(this.at + address.length);
    this.pushPage(address, { kind: 'text', text: address });
    return true;
  }

  private readLink() {
    const isPicture = this.text[this.at] === '!';
    const open = isPicture ? this.at + 1 : this.at;
    if (this.text[open] !== '[' || this.isInLink || this.steps <= 0) {
      this.at += 1;
      return;
    }
    this.brackets ??= matchingBrackets(this.text);
    const close = this.brackets.get(open);
    if (close === undefined || this.text[close + 1] !== '(') {
      this.at = open + 1;
      return;
    }
    const found = destinationAt(this.text, close + 2);
    this.steps -= (found?.end ?? Math.min(this.text.length, close + 2 + longestTarget)) - close;
    if (!found) {
      this.at = open + 1;
      return;
    }
    const label = this.text.slice(open + 1, close);
    this.flush(found.end + 1);
    this.pushLink(label, found.target, isPicture);
  }

  private pushLink(label: string, target: string, isPicture: boolean) {
    const spans = new InlineReader(label, false, true).read();
    const named: readonly Span[] = isPicture
      ? merged([{ kind: 'text', text: label === '' ? t`Picture` : `${t`Picture:`} ` }, ...spans])
      : spans;
    const device = isPicture ? undefined : deviceIn(target);
    const isPage = !isPicture && namesAPage(target);
    if (device !== undefined || isPage || isOpenable(target)) {
      const unnamed: Span = { kind: 'text', text: device ?? target };
      const spans = plainTextOf(named).trim() === '' ? [unnamed] : named;
      if (device !== undefined) this.push({ kind: 'device', device, spans }, depthOf(spans));
      else if (isPage) this.push({ kind: 'page', address: target, spans }, depthOf(spans));
      else this.push({ kind: 'link', target, spans }, depthOf(spans));
      return;
    }
    for (const span of named) this.push(span, depthOf([span]));
    if (target !== '' && !plainTextOf(named).includes(target)) {
      this.push({ kind: 'text', text: ` (${target})` });
    }
  }

  private readWrappedAddress() {
    const from = this.at + 1;
    const end = this.steps > 0 ? this.text.slice(from, from + longestTarget).search(/[\s<>]/) : -1;
    this.steps -= end === -1 ? longestTarget : end;
    const target = end === -1 ? '' : this.text.slice(from, from + end);
    const isPage = target.startsWith('file:') && namesAPage(target);
    if (this.isInLink || this.text[from + end] !== '>' || !(isPage || isOpenable(target))) {
      this.at += 1;
      return;
    }
    this.flush(from + end + 1);
    const shown: Span = { kind: 'text', text: target };
    if (isPage) this.pushPage(target, shown);
    else this.push({ kind: 'link', target, spans: [shown] });
  }

  private readAddress() {
    const before = this.text[this.at - 1] ?? '';
    const isWord = /[\p{L}\p{N}]/u.test(before);
    if (this.isInLink || isWord || this.steps <= 0 || !this.text.startsWith('http', this.at)) {
      this.at += 1;
      return;
    }
    const target = bareTargetAt(this.text, this.at);
    if (target === undefined) {
      this.steps -= longestTarget;
      this.at += 1;
      return;
    }
    this.flush(this.at + target.length);
    this.push({ kind: 'link', target, spans: [{ kind: 'text', text: target }] });
  }

  private readMarks(mark: string) {
    const length = runLength(this.text, this.at);
    const start = this.at;
    const before = this.text[start - 1] ?? '';
    const after = this.text[start + length] ?? '';
    const isLeft =
      !isSpace(after) && (!isPunctuation(after) || isSpace(before) || isPunctuation(before));
    const isRight =
      !isSpace(before) && (!isPunctuation(before) || isSpace(after) || isPunctuation(after));
    const canOpen = isLeft && (mark !== '_' || !isRight || isPunctuation(before));
    const canClose = isRight && (mark !== '_' || !isLeft || isPunctuation(after));
    if ((mark === '~' && length !== 2) || (!canOpen && !canClose)) {
      this.at += length;
      return;
    }
    this.flush(start + length);
    const left = canClose ? this.close(mark, length) : length;
    if (left === 0) return;
    this.push({ kind: 'text', text: mark.repeat(left) });
    if (canOpen) this.open(mark, left, left > 1 || /[\p{L}\p{N}]/u.test(after));
  }

  private open(mark: string, length: number, isSure: boolean) {
    this.openers.push({ mark, at: this.out.length - 1, isSure, length });
    this.waiting.set(mark, (this.waiting.get(mark) ?? 0) + 1);
  }

  private forget(from: number) {
    for (const { mark } of this.openers.splice(from)) {
      this.waiting.set(mark, (this.waiting.get(mark) ?? 0) - 1);
    }
  }

  private close(mark: string, length: number): number {
    let left = length;
    while (left > 0 && (this.waiting.get(mark) ?? 0) > 0) {
      let index = this.openers.length - 1;
      while (index >= 0 && this.openers[index]?.mark !== mark) index -= 1;
      const opener = this.openers[index];
      if (!opener) return left;
      const used = left >= 2 && opener.length >= 2 ? 2 : 1;
      if (!this.wrap(opener, used)) {
        this.forget(0);
        return left;
      }
      this.forget(opener.length === 0 ? index : index + 1);
      left -= used;
    }
    return left;
  }

  private wrap(opener: Opener, used: number): boolean {
    const from = opener.at + 1;
    let depth = 1;
    for (let index = from; index < this.depths.length; index += 1) {
      depth = Math.max(depth, (this.depths[index] ?? 0) + 1);
    }
    if (depth > deepest || from === this.out.length) return false;
    const spans = merged(this.out.splice(from));
    this.depths.length = from;
    opener.length -= used;
    const kind = opener.mark === '~' ? 'deleted' : used === 2 ? 'strong' : 'emphasis';
    const isUsedUp = opener.length === 0;
    if (isUsedUp) {
      this.out.pop();
      this.depths.pop();
    } else {
      this.out[opener.at] = { kind: 'text', text: opener.mark.repeat(opener.length) };
    }
    this.push({ kind, spans }, depth);
    return true;
  }

  private closeWhatIsOpen() {
    for (const opener of this.openers.reverse()) {
      if (!opener.isSure) continue;
      while (opener.length > 0) {
        if (!this.wrap(opener, opener.length >= 2 ? 2 : 1)) return;
      }
    }
  }
}

function depthOf(spans: readonly Span[]): number {
  let depth = 0;
  for (const span of spans) {
    if ('spans' in span) depth = Math.max(depth, depthOf(span.spans) + 1);
  }
  return depth;
}

export function plainTextOf(spans: readonly Span[]): string {
  return spans.map((span) => ('spans' in span ? plainTextOf(span.spans) : span.text)).join('');
}

function merged(spans: readonly Span[]): readonly Span[] {
  const result: Span[] = [];
  for (const span of spans) {
    const last = result.at(-1);
    if (span.kind === 'text' && last?.kind === 'text') {
      result[result.length - 1] = { kind: 'text', text: last.text + span.text };
    } else if (span.kind !== 'text' || span.text !== '') {
      result.push(span);
    }
  }
  return result;
}

export function parseInline(text: string, isUnfinished = false): readonly Span[] {
  return new InlineReader(text, isUnfinished, false).read();
}
