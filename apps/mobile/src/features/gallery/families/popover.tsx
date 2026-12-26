import { Info, SlidersHorizontal } from '@tamagui/lucide-icons';
import { Button, IconButton } from '@tsynapse/ui';
import { Checkbox } from '@tsynapse/ui/choices/checkbox';
import { Popover } from '@tsynapse/ui/popover/popover';
import { useState } from 'react';
import { Text } from 'tamagui';

import { InLine, type Family, type ShownProps } from '../specimen';

function Popovers({ data }: ShownProps) {
  const [on, setOn] = useState(true);
  const [label = ''] = data.labels;
  return (
    <InLine>
      <Popover
        title={data.line}
        opener={(opens) => <IconButton {...opens} label="What this means" icon={Info} />}
      >
        <Text color="$textMuted">{data.text}</Text>
      </Popover>
      <Popover
        title="What to show"
        opener={(opens) => (
          <Button {...opens} look="outline" icon={SlidersHorizontal}>
            {label || 'Show'}
          </Button>
        )}
      >
        {(close) => (
          <>
            <Checkbox label={data.line} value={on} onChange={setOn} />
            <Button look="outline" onPress={close}>
              Done
            </Button>
          </>
        )}
      </Popover>
    </InLine>
  );
}

export const popover: Family = {
  title: 'Over the page',
  folder: 'popover',
  specimens: [
    {
      name: 'Popover',
      Shown: Popovers,
      states: {
        disabled: 'the button that opens it is off instead',
        busy: 'what it holds says so',
        error: 'what it holds says so',
        empty: 'without anything to say there is no button for it',
      },
    },
  ],
};
