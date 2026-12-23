import Svg, { Path, Rect } from 'react-native-svg';
import { encode } from 'uqr';

const quietZone = 4;

const overlap = 1.02;

function pathOf(rows: readonly (readonly boolean[])[]): string {
  return rows
    .flatMap((row, y) =>
      row.flatMap((dark, x) => {
        if (!dark || row[x - 1]) return [];
        const end = row.indexOf(false, x);
        const width = (end < 0 ? row.length : end) - x;
        return [`M${x} ${y}h${width}v${overlap}h-${width}z`];
      }),
    )
    .join('');
}

type CodePictureProps = {
  readonly text: string;
  readonly label: string;
  readonly size: number;
};

export function CodePicture({ text, label, size }: CodePictureProps) {
  const { data, size: modules } = encode(text, { border: quietZone, ecc: 'M' });
  return (
    <Svg
      role="img"
      accessibilityLabel={label}
      width={size}
      height={size}
      viewBox={`0 0 ${modules} ${modules}`}
    >
      <Rect width={modules} height={modules} fill="#ffffff" />
      <Path d={pathOf(data)} fill="#000000" />
    </Svg>
  );
}
