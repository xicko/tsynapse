import type { ReactElement } from 'react';
import { SheetProvider } from 'react-native-actions-sheet';

import { WaitingChanges } from '@/changes/waiting-changes';
import { TransferRunner } from '@/features/files/transfers/transfer-runner';
import { NoteRunner } from '@/features/notes/waiting/note-runner';
import { HubSessionProvider } from '@/hub/hub-session';
import { AppSheets } from '@/sheets/app-sheets';

import type { FakeHub } from './fake-hub';
import { renderInApp } from './render-in-app';

export function renderWithHub(hub: FakeHub, screen: ReactElement) {
  return renderInApp(
    <HubSessionProvider hubUrl={hub.url}>
      <WaitingChanges>
        <TransferRunner />
        <NoteRunner />
        <SheetProvider>
          {screen}
          <AppSheets />
        </SheetProvider>
      </WaitingChanges>
    </HubSessionProvider>,
  );
}
