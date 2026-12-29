import { t } from '@lingui/core/macro';
import { Button, pictures } from '@tsynapse/ui';
import { useState } from 'react';
import { XStack } from 'tamagui';

import { usePlaceName } from '../places';
import { OpenButton } from '../start-row';
import { canOpenWithRoot, type OnThisPhone } from './shells-here';

type ShellsHereProps = {
  readonly openingOn: string | undefined;
  readonly onOpen: (on: OnThisPhone) => void;
};

export function ShellsHere({ openingOn, onOpen }: ShellsHereProps) {
  const [hasRoot] = useState(canOpenWithRoot);
  const displayName = usePlaceName()({ here: 'app' });
  return (
    <XStack gap="$2">
      <OpenButton
        on={{ id: 'app', os: 'android', displayName }}
        busy={openingOn === 'app'}
        onOpen={() => onOpen({ here: 'app' })}
      />
      {hasRoot ? (
        <Button
          width="$row"
          height="auto"
          minH="$row"
          p={0}
          icon={pictures.root}
          busy={openingOn === 'root'}
          aria-label={t`Open with root on this phone`}
          onPress={() => onOpen({ here: 'root' })}
        />
      ) : null}
    </XStack>
  );
}
