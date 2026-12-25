export type Alignment = 'left' | 'center' | 'right';

type Placed = { readonly start: number; readonly source: string };

type Paragraph = Placed & { readonly kind: 'paragraph'; readonly text: string };
export type Heading = Placed & {
  readonly kind: 'heading';
  readonly level: number;
  readonly text: string;
};
type Code = Placed & {
  readonly kind: 'code';
  readonly language: string;
  readonly closed: boolean;
  readonly text: string;
};
type Quote = Placed & { readonly kind: 'quote'; readonly blocks: readonly Block[] };
export type ListItem = Placed & {
  readonly done: boolean | undefined;
  readonly blocks: readonly Block[];
};
export type List = Placed & {
  readonly kind: 'list';
  readonly first: number | undefined;
  readonly items: readonly ListItem[];
};
export type TableRow = Placed & { readonly cells: readonly string[] };
export type Table = Placed & {
  readonly kind: 'table';
  readonly alignments: readonly Alignment[];
  readonly header: readonly string[];
  readonly rows: readonly TableRow[];
};
type Rule = Placed & { readonly kind: 'rule' };

export type Block = Paragraph | Heading | Code | Quote | List | Table | Rule;
