import { mayBecomeAPage } from '../../pages/page-address';

import type { Block } from './blocks';
import { destinationAt } from './inline';
import { interrupts, isBlank } from './lines';
import { longestTarget, mayBecomeOpenable } from './link-targets';

const longestLabel = 300;
const looksBack = 4_000;
const around = /^[\s>]*/;
const itemMarks = /^(?:(?:[-+*]|\d{1,9}[.)])\s+)+/;
const unfinishedBox = /^\[(?:[ xX]\]?)?$/;
const marksOnly = /^(?:#{1,6}|\d{1,9}[.)]?|[-+*_~`=\s]+)$/;
const fenceLine = /^(?:`{3}|~{3})/;
const partOfAFence = /^(?:`+|~+)$/;
const partOfADelimiter = /^[\s|:-]*$/;
const inlineMarks = '*_~`';

function deepestLast(blocks: readonly Block[]): Block | undefined {
  const last = blocks.at(-1);
  if (last?.kind === 'quote') return deepestLast(last.blocks) ?? last;
  if (last?.kind === 'list') return deepestLast(last.items.at(-1)?.blocks ?? []) ?? last;
  return last;
}

function runAt(text: string, from: number): number {
  let end = from;
  while (text[end] === text[from]) end += 1;
  return end - from;
}

function afterCode(line: string, from: number): number | undefined {
  const length = runAt(line, from);
  for (let at = line.indexOf('`', from + length); at !== -1;) {
    const found = runAt(line, at);
    if (found === length) return at + length;
    at = line.indexOf('`', at + found);
  }
  return undefined;
}

function mayStillEnd(destination: string): boolean {
  if (destination.length > longestTarget) return false;
  const space = destination.search(/\s/);
  if (space !== -1) return /^(?:$|["'])/.test(destination.slice(space).trimStart());
  let depth = 0;
  for (const character of destination) {
    if (character === '(') depth += 1;
    if (character === ')') depth -= 1;
    if (depth < 0) return false;
  }
  return true;
}

function afterBracket(line: string, close: number): number | undefined {
  if (close + 1 === line.length) return undefined;
  if (line[close + 1] !== '(') return close + 1;
  const found = destinationAt(line, close + 2);
  if (found) return found.end + 1;
  return mayStillEnd(line.slice(close + 2, close + 3 + longestTarget)) ? undefined : close + 1;
}

function unfinishedLinkIn(line: string): number | undefined {
  const open: number[] = [];
  for (let at = 0; at < line.length; at += 1) {
    const character = line[at];
    if (character === '\\') at += 1;
    else if (character === '`') {
      const end = afterCode(line, at);
      if (end === undefined) break;
      at = end - 1;
    } else if (character === '[') open.push(line[at - 1] === '!' ? at - 1 : at);
    else if (character === ']') {
      const start = open.pop();
      if (start === undefined) continue;
      const end = afterBracket(line, at);
      if (end === undefined) return open[0] ?? start;
      at = end - 1;
    }
  }
  return open.find((start) => line.length - start <= longestLabel);
}

function withoutUnfinishedLink(line: string): string {
  const start = unfinishedLinkIn(line);
  const shown = start === undefined ? line : line.slice(0, start);
  const wrapped = shown.lastIndexOf('<');
  if (wrapped === -1 || shown.length - wrapped > longestTarget) return shown;
  const address = shown.slice(wrapped + 1);
  const mayBecomeALink = mayBecomeOpenable(address) || mayBecomeAPage(address);
  const isUnfinished = !/[\s>]/.test(address) && mayBecomeALink;
  return isUnfinished ? shown.slice(0, wrapped) : shown;
}

function withoutLoneSurrogate(line: string): string {
  const last = line.charCodeAt(line.length - 1);
  return last >= 0xd800 && last <= 0xdbff ? line.slice(0, -1) : line;
}

function sureText(line: string): string {
  const from = Math.max(0, line.length - looksBack);
  const shown = line.slice(0, from) + withoutUnfinishedLink(line.slice(from));
  let end = shown.length;
  while (end > 0 && inlineMarks.includes(shown[end - 1] ?? ' ')) end -= 1;
  if (end === shown.length && /(?:\\|(?:^|\s)!)$/.test(shown.slice(-2))) end -= 1;
  return withoutLoneSurrogate(shown.slice(0, end));
}

function saysNothingYet(line: string): boolean {
  const marks = itemMarks.exec(line)?.[0] ?? '';
  const rest = line.slice(marks.length).trimEnd();
  if (rest === '' || marksOnly.test(rest) || fenceLine.test(rest)) return true;
  return marks !== '' && unfinishedBox.test(rest);
}

function unwrapped(line: string): string {
  return line.replace(around, '');
}

export function sureLength(text: string, whole: readonly Block[]): number {
  const start = text.lastIndexOf('\n') + 1;
  const line = text.slice(start);
  const rest = unwrapped(line);
  const last = deepestLast(whole);
  if (last?.kind === 'code' && !last.closed) {
    return start + (partOfAFence.test(rest.trimEnd()) ? 0 : withoutLoneSurrogate(line).length);
  }

  const before = text.lastIndexOf('\n', start - 2) + 1;
  const lineBefore = start === 0 ? '' : unwrapped(text.slice(before, start - 1));
  const touches = !isBlank(lineBefore);
  if (touches && last?.kind === 'table' && !interrupts(rest)) return start;
  const mayBeAHead = touches && last?.kind === 'paragraph' && lineBefore.startsWith('|');
  if (mayBeAHead && partOfADelimiter.test(rest)) return before;
  if (rest.startsWith('|') || saysNothingYet(rest)) return start;

  const sure = sureText(line);
  return saysNothingYet(unwrapped(sure)) ? start : start + sure.length;
}
