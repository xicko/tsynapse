import type { Device } from '@tsynapse/api';
import { ChevronDown } from '@tamagui/lucide-icons';
import { Button, EmptyState, PlatformIcon } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useEffect, useState, type ReactNode } from 'react';
import { Keyboard, Platform } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { SizableText, Tabs, Text, View, XStack } from 'tamagui';

import { textIn, useKeepInAddress } from '@/components/keep-in-address';
import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { PaneWidth, useHasDetails } from '@/navigation/layout-store';
import { QueryView } from '@/queries/query-view';

import { ActionsTab } from './actions-tab';
import { ConnectionStatus } from './connection-status';
import { useRemoteStore } from './remote-store';
import { TerminalTab } from './terminal-tab';
import { ToolsTab } from './tools-tab';

const sections = [
  { value: 'terminal', title: 'Terminal' },
  { value: 'actions', title: 'Actions' },
  { value: 'tools', title: 'Tools' },
] as const;

type Section = (typeof sections)[number];

const [{ value: firstSection }, ...besideTerminal] = sections;
const [{ value: firstBeside }] = besideTerminal;
const controlsWidth = 380;
const sectionNamed = (name: string | undefined) =>
  sections.find(({ value }) => value === name)?.value ?? firstSection;

const reachable = Platform.OS === 'web' ? {} : { accessible: true };

function findSelected(devices: readonly Device[], chosenId: string | null): Device | undefined {
  const ready = devices.filter((device) => adbAddress(device) !== undefined);
  if (chosenId !== null) return ready.find(({ id }) => id === chosenId);
  return ready.length === 1 ? ready[0] : undefined;
}

function DeviceSelector({ selected }: { readonly selected: Device | undefined }) {
  return (
    <Button
      look="ghost"
      rounded={0}
      height={48}
      borderBottomWidth={1}
      borderBottomColor="$borderColor"
      aria-label={selected ? `Device: ${selected.displayName}` : 'Select device'}
      onPress={() => void SheetManager.show('remote-device-sheet')}
    >
      <XStack items="center" gap="$2" maxW="90%">
        <PlatformIcon platform="android" size={18} />
        <Text shrink={1} numberOfLines={1}>
          {selected?.displayName ?? 'Select device'}
        </Text>
        <View shrink={0}>
          <ChevronDown size={16} />
        </View>
      </XStack>
    </Button>
  );
}

type SectionTabsProps = {
  readonly shown: readonly Section[];
  readonly section: string;
  readonly onSection: (section: string) => void;
  readonly children: ReactNode;
};

function SectionTabs({ shown, section, onSection, children }: SectionTabsProps) {
  return (
    <Tabs
      flex={1}
      flexDirection="column"
      orientation="horizontal"
      activationMode="manual"
      value={section}
      onValueChange={onSection}
    >
      <Tabs.List
        rounded={0}
        bg="$background"
        borderBottomWidth={1}
        borderBottomColor="$borderColor"
        aria-label="Remote control"
      >
        {shown.map(({ value, title }) => (
          <Tabs.Tab
            key={value}
            value={value}
            {...reachable}
            grow={1}
            shrink={1}
            flexBasis={0}
            minH={44}
            bg="$background"
            pressStyle={{ bg: '$backgroundPress' }}
            borderBottomWidth={section === value ? 2 : 0}
            borderBottomColor="$accentText"
          >
            <SizableText>{title}</SizableText>
          </Tabs.Tab>
        ))}
      </Tabs.List>
      {children}
    </Tabs>
  );
}

type RemotePanelProps = {
  readonly device: Device;
  readonly section: string;
  readonly onSection: (section: string) => void;
};

function RemotePanel({ device, section, onSection }: RemotePanelProps) {
  const [draft, setDraft] = useState('');
  const hasColumn = useHasDetails();
  const terminal = (
    <TerminalTab key={device.id} deviceId={device.id} draft={draft} onDraft={setDraft} />
  );
  const controls = (
    <>
      <Tabs.Content value="actions" flex={1}>
        <ActionsTab key={device.id} deviceId={device.id} />
      </Tabs.Content>
      <Tabs.Content value="tools" flex={1}>
        <ToolsTab device={device} />
      </Tabs.Content>
    </>
  );
  return (
    <>
      <ConnectionStatus key={`${device.id} ${adbAddress(device)}`} device={device} />
      {hasColumn ? (
        <XStack flex={1}>
          <View flex={1} minW={0} role="region" aria-label="Terminal">
            {terminal}
          </View>
          <View width={controlsWidth} borderLeftWidth={1} borderColor="$borderColor">
            <PaneWidth value={controlsWidth}>
              <SectionTabs
                shown={besideTerminal}
                section={section === firstSection ? firstBeside : section}
                onSection={onSection}
              >
                {controls}
              </SectionTabs>
            </PaneWidth>
          </View>
        </XStack>
      ) : (
        <SectionTabs shown={sections} section={section} onSection={onSection}>
          <Tabs.Content value="terminal" flex={1}>
            {terminal}
          </Tabs.Content>
          {controls}
        </SectionTabs>
      )}
    </>
  );
}

function Remote({ devices }: { readonly devices: readonly Device[] }) {
  const { deviceId: chosenId, selectDevice } = useRemoteStore();
  const address = useLocalSearchParams();
  const [section, setSection] = useState(() => sectionNamed(textIn(address, 'section')));
  const phones = devices.filter(isAndroid);
  const selected = findSelected(phones, chosenId);
  const selectedId = selected?.id;
  useKeepInAddress({ section: section === firstSection ? undefined : section });

  const openSection = (next: string) => {
    Keyboard.dismiss();
    setSection(sectionNamed(next));
  };

  useEffect(() => {
    if (selectedId !== undefined) selectDevice(selectedId);
  }, [selectedId, selectDevice]);

  if (phones.length === 0) {
    return (
      <EmptyState
        title="No Android device yet"
        message="Android phones and tablets on your tailnet can be controlled from here."
      />
    );
  }
  return (
    <>
      <DeviceSelector selected={selected} />
      {selected ? (
        <RemotePanel device={selected} section={section} onSection={openSection} />
      ) : (
        <EmptyState
          title="No device selected"
          message="Select the Android device to control. It needs wireless debugging and an ADB port."
        />
      )}
    </>
  );
}

export function ShellScreen() {
  return (
    <View flex={1} bg="$background">
      <QueryView query={useDevices()} loading="Fetching devices…" failed="Failed to load devices">
        {(devices) => <Remote devices={devices} />}
      </QueryView>
    </View>
  );
}
