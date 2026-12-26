import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';

import { isBlank } from '../../components/name-parts';

export type Column<Row> = {
  readonly key: string;
  readonly title: string;
  readonly value: (row: Row) => string | number | undefined;
  readonly text?: (row: Row) => string;
  readonly show?: (row: Row) => ReactNode;
  readonly numeric?: boolean;
  readonly sorts?: boolean;
  readonly width?: number;
};

export type Columns<Row> = readonly Column<Row>[];

const usualWidth = 160;
const widthOfNumbers = 112;

export function widthOf<Row>({ width, numeric }: Column<Row>): number {
  return width ?? (numeric ? widthOfNumbers : usualWidth);
}

export function textOf<Row>({ value, text }: Column<Row>, row: Row): string {
  if (text) return text(row);
  const plain = value(row);
  return typeof plain === 'number' ? plain.toLocaleString('en') : (plain ?? '');
}

export function inWords<Row>(columns: Columns<Row>, row: Row): string {
  return columns
    .map((column, index) => ({ text: textOf(column, row), title: index > 0 && column.title }))
    .filter(({ text }) => !isBlank(text))
    .map(({ text, title }) => (title ? `${title}: ${text}` : text))
    .join(', ');
}

export function usePlaceOf() {
  const { fontScale } = useWindowDimensions();
  return <Row>(column: Column<Row>) => {
    const width = widthOf(column) * fontScale;
    return { width, flexGrow: width, flexShrink: 0 } as const;
  };
}
