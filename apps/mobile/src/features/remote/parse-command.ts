import { t } from '@lingui/core/macro';
export const maxArguments = 64;

export type ParsedCommand =
  | { readonly words: readonly string[]; readonly problem?: undefined }
  | { readonly words?: undefined; readonly problem: string };

const token = /\s+|'([^']*)'|"((?:\\[\s\S]|[^"\\])*)"|\\([\s\S])|([^\s'"\\]+)/y;
const escapedInQuotes = /\\(["\\$`\n])/g;

export function straightenQuotes(text: string): string {
  return text
    .replace(/[\u2018\u2019]/g, "'")
    .replace(/[\u201c\u201d]/g, '"')
    .replace(/\u2014/g, '--');
}

function splitWords(text: string): ParsedCommand {
  const words: string[] = [];
  let word: string | undefined;
  token.lastIndex = 0;
  while (token.lastIndex < text.length) {
    const start = token.lastIndex;
    const found = token.exec(text);
    if (!found) {
      return {
        problem:
          text[start] === '\\' ? t`The command ends with a backslash.` : t`A quote is not closed.`,
      };
    }
    const [, single, double, escaped, plain] = found;
    const part = single ?? double?.replace(escapedInQuotes, '$1') ?? escaped ?? plain;
    if (part !== undefined) word = (word ?? '') + part;
    else if (word !== undefined) {
      words.push(word);
      word = undefined;
    }
  }
  if (word !== undefined) words.push(word);
  return { words };
}

export function parseCommand(text: string): ParsedCommand {
  const parsed = splitWords(text);
  if (parsed.words === undefined) return parsed;
  const words = parsed.words[0] === 'adb' ? parsed.words.slice(1) : parsed.words;
  if (words.length === 0) return { problem: t`Enter a command, such as shell getprop.` };
  if (words.length > maxArguments) {
    return { problem: t`Use at most ${maxArguments} words. Put quotes around the shell command.` };
  }
  return { words };
}
