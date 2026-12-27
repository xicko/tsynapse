import { UserRound } from '@tamagui/lucide-icons';
import { useState, type ReactElement } from 'react';
import { Avatar as Picture } from 'tamagui';

import { shortWait } from '../components/pressable';
import { Text } from '../components/text';

const sizes = { small: 24, usual: 40, large: 64 } as const;
const letterShare = 0.4;
const iconShare = 0.55;

export function initialsOf(name: string): string {
  const words = name.split(/\s+/u).map((word) => word.replace(/^[^\p{L}\p{N}]+/u, ''));
  const letters = words.flatMap((word) => Array.from(word).slice(0, 1));
  const [first = ''] = letters;
  const last = letters.length > 1 ? (letters.at(-1) ?? '') : '';
  return `${first}${last}`.toLocaleUpperCase();
}

type AvatarProps = {
  readonly name: string;
  readonly picture?: string | undefined;
  readonly icon?: ReactElement;
  readonly size?: keyof typeof sizes;
  readonly square?: boolean;
  readonly label?: string;
};

export function Avatar({
  name,
  picture,
  icon,
  size = 'usual',
  square = false,
  label,
}: AvatarProps) {
  const [failed, setFailed] = useState<string>();
  const shown = picture === failed ? undefined : picture;
  const width = sizes[size];
  const initials = initialsOf(name);
  return (
    <Picture
      key={shown ?? ''}
      size={width}
      shrink={0}
      rounded={square ? '$3' : '$round'}
      {...(label ? { role: 'img', 'aria-label': label } : { 'aria-hidden': true })}
    >
      {shown ? (
        <Picture.Image
          aria-hidden
          alt=""
          source={{ uri: shown }}
          onLoadingStatusChange={(status) => {
            if (status === 'error') setFailed(shown);
          }}
        />
      ) : null}
      <Picture.Fallback
        {...(shown ? { delayMs: shortWait } : {})}
        items="center"
        justify="center"
        bg="$control"
      >
        {icon ??
          (initials ? (
            <Text
              select="none"
              allowFontScaling={false}
              fontSize={width * letterShare}
              lineHeight={width}
              fontWeight="600"
              color="$color"
            >
              {initials}
            </Text>
          ) : (
            <UserRound size={width * iconShare} color="$textMuted" />
          ))}
      </Picture.Fallback>
    </Picture>
  );
}
