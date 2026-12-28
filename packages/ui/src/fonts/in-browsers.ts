import cyrillic from '../../assets/fonts/web/inter-cyrillic.woff2';
import latin from '../../assets/fonts/web/inter-latin.woff2';
import rest from '../../assets/fonts/web/inter-rest.woff2';

export const fontParts = [
  {
    source: latin,
    characters:
      'U+20-FF,U+131,U+152-153,U+2BB-2BC,U+2C6,U+2DA,U+2DC,U+2000-206F,U+20A0-20C0,U+2100-214F,U+2190-23FF,U+2500-27BF,U+FEFF,U+FFFD',
  },
  { source: cyrillic, characters: 'U+400-52F,U+1C80-1C8F,U+2DE0-2DFF,U+A640-A69F' },
  {
    source: rest,
    characters:
      'U+100-130,U+132-151,U+154-2BA,U+2BD-2C5,U+2C7-2D9,U+2DB,U+2DD-3FF,U+E3F,U+1D00-1FFF,U+2070-209F,U+20D0-20F0,U+2150-218F,U+2400-24FF,U+27C0-27FF,U+2900-2BFF,U+2C60-2C7F,U+2E00-2E7F,U+A700-A7FF,U+A92E,U+E000-F8FF,U+1F100-1F1FF,U+1F800-1F8FF',
  },
] as const;
