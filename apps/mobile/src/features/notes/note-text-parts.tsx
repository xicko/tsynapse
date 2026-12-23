import { Platform } from 'react-native';
import { Text } from 'tamagui';

import { notePartsOf } from './note-parts';
import { openAddress } from './open-address';

function linkProps(link: string): object {
  if (Platform.OS !== 'web') return { role: 'link', onPress: () => void openAddress(link) };
  return { tag: 'a', href: link, target: '_blank', rel: 'noopener noreferrer' };
}

export function NoteTextParts({ body }: { readonly body: string }) {
  return notePartsOf(body).map(({ text, link }, index) =>
    link === undefined ? (
      text
    ) : (
      <Text
        key={`${index} ${link}`}
        color="$accentText"
        textDecorationLine="underline"
        {...linkProps(link)}
      >
        {text}
      </Text>
    ),
  );
}
