import type { ReactNode } from 'react';
import { XStack } from 'tamagui';

import { RowPicture, type RowIcon } from './row-picture';
import { endGoesBelow, rowShape } from './row-shape';
import { RowText, type RowTextProps } from './row-text';

type InfoRowProps = Pick<RowTextProps, 'title' | 'detail' | 'problem'> & {
  readonly icon: RowIcon;
  readonly isLive?: boolean;
  readonly children?: ReactNode;
};

export function InfoRow({ icon, title, detail, problem, isLive = false, children }: InfoRowProps) {
  return (
    <XStack
      {...rowShape}
      {...endGoesBelow}
      role="group"
      aria-label={title}
      aria-live={isLive ? 'polite' : 'off'}
    >
      <RowPicture icon={icon} isWrong={Boolean(problem)} />
      <RowText title={title} detail={detail} problem={problem} icon={icon} beforeAnEnd />
      {children ? (
        <XStack shrink={0} marginInlineStart="auto" items="center">
          {children}
        </XStack>
      ) : null}
    </XStack>
  );
}
