export type DividerLineProps = {
  readonly label: string;
  readonly orientation: 'vertical' | 'horizontal';
  readonly value: number;
  readonly least: number;
  readonly most: number;
  readonly towardsEnd?: 1 | -1;
  readonly grip?: number;
  readonly onMove: (value: number) => void;
  readonly onDone: (value: number) => void;
  readonly onReset: () => void;
};

export function DividerLine(_props: DividerLineProps): null {
  return null;
}
