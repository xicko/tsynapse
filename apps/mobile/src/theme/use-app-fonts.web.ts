import { fontParts } from '@tsynapse/ui/fonts/in-browsers';
import { Asset } from 'expo-asset';

const elementId = 'app-fonts';

function addFontFaces() {
  if (document.getElementById(elementId)) return;
  const style = document.createElement('style');
  style.id = elementId;
  style.textContent = fontParts
    .map(({ source, characters }) => {
      const { uri } = Asset.fromModule(source);
      return `@font-face{font-family:Inter;font-weight:300 700;font-display:swap;src:url("${uri}") format("woff2");unicode-range:${characters}}`;
    })
    .join('');
  document.head.append(style);
}

addFontFaces();

export function useAppFonts(): boolean {
  return true;
}
