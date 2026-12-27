import { useState, type ReactNode } from 'react';
import { YStack } from 'tamagui';

type KeptRoomProps = { readonly children: ReactNode };

export function KeptRoom({ children }: KeptRoomProps) {
  const [room, setRoom] = useState(0);
  return (
    <YStack
      minH={room}
      onLayout={({ nativeEvent }) => {
        const { height } = nativeEvent.layout;
        setRoom((last) => Math.max(last, height));
      }}
    >
      {children}
    </YStack>
  );
}
