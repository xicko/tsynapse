import {
  boxOf,
  Button,
  type ButtonProps,
  RoomForPictures,
  scale,
  useRoomForPictures,
} from '@tsynapse/ui';
import { useLayoutEffect, useRef, type ComponentRef, type ReactNode } from 'react';
import { XStack } from 'tamagui';

import { DeleteButton, type DeleteButtonProps } from './delete-button';

type RowProps = { readonly children: ReactNode };

function ButtonsInRoom({ children }: RowProps) {
  const { watch } = useRoomForPictures();
  const row = useRef<ComponentRef<typeof XStack>>(null);
  useLayoutEffect(
    () =>
      watch(() => {
        const height = boxOf(row.current)?.height ?? 0;
        return Math.max(1, Math.round(height / scale.size.true));
      }),
    [watch],
  );
  return (
    <XStack ref={row} justify="flex-end" flexWrap="wrap" gap="$2">
      {children}
    </XStack>
  );
}

export function CardActions({ children }: RowProps) {
  return (
    <RoomForPictures>
      <ButtonsInRoom>{children}</ButtonsInRoom>
    </RoomForPictures>
  );
}

export function CardAction({ icon, ...rest }: ButtonProps) {
  const { shows } = useRoomForPictures();
  return <Button px="$3" {...(icon && shows ? { icon } : {})} {...rest} />;
}

export function CardDelete(props: Omit<DeleteButtonProps, 'bare'>) {
  const { shows } = useRoomForPictures();
  return <DeleteButton bare={!shows} px="$3" marginInlineEnd="auto" {...props} />;
}
