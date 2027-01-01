import { Text, TextPart } from '@tsynapse/ui';
import { useTheme } from 'tamagui';

import { openAddress } from '@/features/notes/open-address';

type Credit = { readonly text: string; readonly url: string };

const ofTheMap: readonly Credit[] = [
  { text: '© OpenStreetMap', url: 'https://www.openstreetmap.org/copyright' },
  { text: 'OpenMapTiles', url: 'https://openmaptiles.org' },
  { text: 'OpenFreeMap', url: 'https://openfreemap.org' },
];

export function MapCredits({ others }: { readonly others: readonly Credit[] }) {
  const theme = useTheme();
  const textShadow = `0 0 3px ${theme.background.val}, 0 0 3px ${theme.background.val}`;
  const shown = new Map([...ofTheMap, ...others].map((credit) => [credit.url, credit]));
  return (
    <Text shrink={1} px="$1" fontSize="$0.5" color="$textMuted" style={{ textShadow }}>
      {[...shown.values()].map(({ text, url }, index) => (
        <TextPart
          key={url}
          role="link"
          cursor="pointer"
          color="$textMuted"
          onPress={() => void openAddress(url)}
        >
          {index > 0 ? `  ${text}` : text}
        </TextPart>
      ))}
    </Text>
  );
}
