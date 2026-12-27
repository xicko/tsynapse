import { TextPart } from '@tsynapse/ui';
import { Platform } from 'react-native';

import { notePartsOf } from './note-parts';
import { openAddress } from './open-address';

const opensByItself = Platform.OS === 'web';

export function NoteTextParts({ body }: { readonly body: string }) {
  return notePartsOf(body).map(({ text, link }, index) =>
    link === undefined ? (
      text
    ) : (
      <TextPart
        key={`${index} ${link}`}
        inText
        external
        tone="accent"
        to={link}
        {...(opensByItself ? {} : { onPress: () => void openAddress(link) })}
      >
        {text}
      </TextPart>
    ),
  );
}
