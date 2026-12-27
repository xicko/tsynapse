import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';

import { SheetScroll } from '@/components/sheet-scroll';

import { AnswerArea } from './answer-area';
import { NotificationActions, NotificationText } from './notification-details';
import type { NotificationApp } from './notification-filter';
import { blockApp } from './notification-menu';
import { usePutAway } from './notification-removal';
import { appNameOf, headingOf } from './notification-text';
import { NotificationView } from './notification-view';
import { useOneNotification } from './notifications-queries';
import { idsOfMessage } from './same-message';

const sheetId = 'notification-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'notification-sheet': SheetDefinition<{
      payload: { readonly notificationId: string };
      returnValue: NotificationApp | undefined;
    }>;
  }
}

async function leaveAndBlock(appId: string) {
  await SheetManager.hide(sheetId);
  await blockApp(appId);
}

function OpenedNotification({ notificationId }: { readonly notificationId: string }) {
  const query = useOneNotification(notificationId);
  const { notification } = query;
  const putAway = usePutAway();
  return (
    <BottomSheet
      id={sheetId}
      title={notification ? headingOf(notification) : 'Notification'}
      subtitle={notification && appNameOf(notification)}
    >
      <NotificationView query={query}>
        {(loaded) => (
          <>
            <SheetScroll shareOfScreen={0.5}>
              <NotificationText notification={loaded} />
              <AnswerArea notification={loaded} />
            </SheetScroll>
            <NotificationActions
              notification={loaded}
              onOnly={(app) => void SheetManager.hide(sheetId, { payload: app })}
              onBlock={(appId) => void leaveAndBlock(appId)}
              onDelete={() => {
                putAway([notificationId], idsOfMessage(loaded));
                void SheetManager.hide(sheetId);
              }}
            />
          </>
        )}
      </NotificationView>
    </BottomSheet>
  );
}

export function NotificationSheet({ payload }: SheetProps<'notification-sheet'>) {
  return payload ? <OpenedNotification notificationId={payload.notificationId} /> : null;
}
