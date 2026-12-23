import { act } from '@testing-library/react-native';
import { useEffect, useImperativeHandle, useState } from 'react';
import { View } from 'react-native';

import type {
  EmulatorCommand,
  EmulatorEvents,
  EmulatorSettings,
  EmulatorViewProps,
} from '../emulator/emulator-types';

type Latest = EmulatorEvents & { readonly settings: EmulatorSettings };

function createFakeEmulator() {
  const commands: EmulatorCommand[] = [];
  let latest: Latest | undefined;
  return {
    commands,
    run: (command: unknown) => {
      commands.push(command as EmulatorCommand);
    },
    update: (props: Latest) => {
      latest = props;
    },
    props: () => {
      if (!latest) throw new Error('The terminal is not shown yet');
      return latest;
    },
  };
}

type FakeEmulator = ReturnType<typeof createFakeEmulator>;

const shown = new Set<FakeEmulator>();

export function FakeEmulatorView({ ref, ...props }: EmulatorViewProps) {
  const [fake] = useState(createFakeEmulator);
  useImperativeHandle(ref, () => ({ run: fake.run }), [fake]);
  useEffect(() => fake.update(props));
  useEffect(() => {
    shown.add(fake);
    fake.props().onReady({ columns: 40, rows: 20 });
    return () => {
      shown.delete(fake);
    };
  }, [fake]);
  return <View accessible aria-label={props.settings.label} />;
}

export function emulators(): readonly FakeEmulator[] {
  return [...shown];
}

export function lastEmulator(): FakeEmulator {
  const emulator = emulators().at(-1);
  if (!emulator) throw new Error('No terminal is shown');
  return emulator;
}

export function emulate(work: (events: EmulatorEvents) => void) {
  act(() => work(lastEmulator().props()));
}
