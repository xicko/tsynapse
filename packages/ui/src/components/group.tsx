import type { ReactNode } from 'react';
import { YStack } from 'tamagui';

import { oneOff } from '../theme/one-off';
import { RoomForPictures } from './room-for-pictures';

const underTheFrame = {
  marginTop: oneOff(-1, 'the line of the first row lies under the frame'),
};
const leastLetters = 12;

export function Group({ children }: { readonly children: ReactNode }) {
  return (
    <YStack
      bg="$surface"
      borderWidth="$line.hairline"
      borderColor="$borderColor"
      rounded="$5"
      overflow="hidden"
    >
      <RoomForPictures leastLetters={leastLetters} style={underTheFrame}>
        {children}
      </RoomForPictures>
    </YStack>
  );
}

type GroupPartProps = {
  readonly first: boolean;
  readonly last: boolean;
  readonly children: ReactNode;
};

export function GroupPart({ first, last, children }: GroupPartProps) {
  return (
    <YStack
      bg="$surface"
      borderColor="$borderColor"
      borderWidth="$line.hairline"
      borderBottomWidth={last ? '$line.hairline' : 0}
      borderTopLeftRadius={first ? '$5' : 0}
      borderTopRightRadius={first ? '$5' : 0}
      borderBottomLeftRadius={last ? '$5' : 0}
      borderBottomRightRadius={last ? '$5' : 0}
      overflow="hidden"
    >
      <YStack mt={underTheFrame.marginTop}>{children}</YStack>
    </YStack>
  );
}
