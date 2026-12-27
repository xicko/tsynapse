import { plural } from '@lingui/core/macro';

export const showLines = (lines: number) =>
  plural(lines, { one: 'Show # more line', other: 'Show # more lines' });

export const showCharacters = (characters: number) =>
  plural(characters, { one: 'Show # more character', other: 'Show # more characters' });
