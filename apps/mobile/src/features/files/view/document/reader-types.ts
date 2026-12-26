import type { DOMProps } from 'expo/dom';

export type ReaderProblem = 'locked' | 'broken' | 'unreachable' | 'silent';

export type ReaderViewProps = {
  readonly sizeBytes: number;
  readonly label: string;
  readonly background: string;
  readonly readPart: (begin: number, end: number) => Promise<string>;
  readonly readDecoder: (name: string) => Promise<string>;
  readonly onPage: (page: number, pages: number) => void;
  readonly onProblem: (problem: ReaderProblem) => void;
  readonly onLink: (address: string) => void;
  readonly dom?: DOMProps;
};
