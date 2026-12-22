import { fontFaces } from '@tsynapse/ui/fonts';
import { useFonts } from 'expo-font';

const fonts = Object.fromEntries(fontFaces.map(({ name, source }) => [name, source]));

export function useAppFonts(): boolean {
  const [loaded, error] = useFonts(fonts);
  return loaded || error !== null;
}
