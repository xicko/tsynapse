import { fontFaces } from '@tsynapse/ui/fonts';
import { Asset } from 'expo-asset';

const elementId = 'app-fonts';

function addFontFaces() {
  if (document.getElementById(elementId)) return;
  const style = document.createElement('style');
  style.id = elementId;
  style.textContent = fontFaces
    .map(({ weight, source }) => {
      const { uri } = Asset.fromModule(source);
      return `@font-face{font-family:Inter;font-weight:${weight};font-display:swap;src:url("${uri}")}`;
    })
    .join('');
  document.head.append(style);
}

addFontFaces();

export function useAppFonts(): boolean {
  return true;
}
