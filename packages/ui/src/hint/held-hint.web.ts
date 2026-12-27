import { hintName } from './watch-hints';

export const hintFor = (text: string): object => ({ [hintName]: text });
