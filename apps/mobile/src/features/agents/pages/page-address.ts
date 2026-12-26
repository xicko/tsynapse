import { apiUrl } from '@tsynapse/api';

const longest = 600;
const file = 'file://';
const ending = /\.html?(?:#[^\s#]*)?$/i;
const invisible = /[\p{Cc}\p{Cf}\p{Zl}\p{Zp}]/u;
const otherScheme = /^(?!file:)[a-z][a-z\d+.-]+:/i;
const noPath = /[*?"<>|{}$]/;
const startOfAPath = /^(?:file:\/\/(?:localhost)?|~)?\/[^\s/]/i;
const longestStart = 'file://localhost/ '.length;
const upToTheEnding =
  /^[^\s<>"'`|]*?\.html?(?![\p{L}\p{N}/\\]|[-_.][\p{L}\p{N}])(?:#[\p{L}\p{N}_-]+)?/iu;

export function namesAPage(address: string): boolean {
  if (address.length > longest || !ending.test(address) || invisible.test(address)) return false;
  return !otherScheme.test(address) && !address.startsWith('//') && !address.startsWith('#');
}

export const isPathOfAPage = (code: string) =>
  /[\\/]/.test(code) && !noPath.test(code) && namesAPage(code);

export const startsAPath = (text: string, from: number) =>
  startOfAPath.test(text.slice(from, from + longestStart));

export function barePageAt(text: string, from: number): string | undefined {
  const found = upToTheEnding.exec(text.slice(from, from + longest))?.[0];
  return found !== undefined && namesAPage(found) ? found : undefined;
}

export function mayBecomeAPage(start: string): boolean {
  const lower = start.toLowerCase();
  return file.startsWith(lower) || lower.startsWith(file);
}

const pageAddress = (hubUrl: string, pageId: string, what: 'view' | 'document') =>
  `${apiUrl(hubUrl)}/agent-pages/${pageId}/${what}`;

export const viewAddress = (hubUrl: string, pageId: string) => pageAddress(hubUrl, pageId, 'view');

export const framedAddress = (hubUrl: string, pageId: string) =>
  `${viewAddress(hubUrl, pageId)}?replies=true`;

export function staysInPage(target: string, hubUrl: string, pageId: string): boolean {
  if (target === 'about:blank' || target === 'about:srcdoc') return true;
  const [address] = target.split(/[?#]/, 1);
  return (
    address === pageAddress(hubUrl, pageId, 'view') ||
    address === pageAddress(hubUrl, pageId, 'document')
  );
}
