import { TextBox, type TextBoxProps } from '@tsynapse/ui/fields/text-box';

import { useRoomForField } from './room-for-field';

type MultilineFieldProps = Omit<TextBoxProps, 'isDraft' | 'room'>;

export function MultilineField(field: MultilineFieldProps) {
  return <TextBox isDraft {...field} room={useRoomForField()} />;
}
