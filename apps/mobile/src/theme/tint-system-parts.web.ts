import type { ThemeName } from '@tsynapse/ui';

export function tintSystemParts(theme: ThemeName) {
  document.documentElement.style.colorScheme = theme;
}
