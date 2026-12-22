import bold from '../../assets/fonts/Inter_Bold.ttf';
import light from '../../assets/fonts/Inter_Light.ttf';
import medium from '../../assets/fonts/Inter_Medium.ttf';
import regular from '../../assets/fonts/Inter_Regular.ttf';
import semiBold from '../../assets/fonts/Inter_SemiBold.ttf';

export const fontFaces = [
  { name: 'Inter_300Light', weight: 300, source: light },
  { name: 'Inter_400Regular', weight: 400, source: regular },
  { name: 'Inter_500Medium', weight: 500, source: medium },
  { name: 'Inter_600SemiBold', weight: 600, source: semiBold },
  { name: 'Inter_700Bold', weight: 700, source: bold },
] as const;
