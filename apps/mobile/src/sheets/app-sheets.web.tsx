import { ConfirmSheet, MenuSheet } from '@tsynapse/ui';
import { PickerSheet } from '@tsynapse/ui/dates/picker-sheet';
import { ComboboxSheet } from '@tsynapse/ui/fields/combobox-sheet';
import { lateSheet, SheetHost } from '@tsynapse/ui/sheets';

import { PartsOfSheet } from './parts-of-sheet';

export const sheets = {
  'adb-help-sheet': lateSheet(
    async () => (await import('@/features/remote/adb-help-sheet')).AdbHelpSheet,
  ),
  'adb-pair-sheet': lateSheet(
    async () => (await import('@/features/remote/pair-sheet')).AdbPairSheet,
  ),
  'adb-port-sheet': lateSheet(
    async () => (await import('@/features/devices/adb-port-sheet')).AdbPortSheet,
  ),
  'add-computer-sheet': lateSheet(
    async () => (await import('@/features/nodes/add-computer-sheet')).AddComputerSheet,
  ),
  'add-device-sheet': lateSheet(
    async () => (await import('@/features/connect/add-device-sheet')).AddDeviceSheet,
  ),
  'always-sheet': lateSheet(
    async () => (await import('@/features/agents/always/always-sheet')).AlwaysSheet,
  ),
  'ask-opinion-sheet': lateSheet(
    async () => (await import('@/features/agents/opinions/ask-opinion-sheet')).AskOpinionSheet,
  ),
  'character-sheet': lateSheet(
    async () => (await import('@/features/devices/characters/character-sheet')).CharacterSheet,
  ),
  'combobox-sheet': ComboboxSheet,
  'command-history-sheet': lateSheet(
    async () => (await import('@/features/remote/command-history-sheet')).CommandHistorySheet,
  ),
  'confirm-sheet': ConfirmSheet,
  'connection-sheet': lateSheet(
    async () => (await import('@/events/connection-sheet')).ConnectionSheet,
  ),
  'device-name-sheet': lateSheet(
    async () => (await import('@/features/devices/device-name-sheet')).DeviceNameSheet,
  ),
  'camera-folder-sheet': lateSheet(
    async () => (await import('@/features/services/camera/camera-folder-sheet')).CameraFolderSheet,
  ),
  'entry-name-sheet': lateSheet(
    async () => (await import('@/features/explorer/entry-name-sheet')).EntryNameSheet,
  ),
  'server-key-sheet': lateSheet(
    async () => (await import('@/features/explorer/server-key-sheet')).ServerKeySheet,
  ),
  'server-sheet': lateSheet(
    async () => (await import('@/features/explorer/server-sheet')).ServerSheet,
  ),
  'taken-name-sheet': lateSheet(
    async () => (await import('@/features/explorer/taken-name-sheet')).TakenNameSheet,
  ),
  'last-changes-sheet': lateSheet(
    async () => (await import('@/features/explorer/last-changes-sheet')).LastChangesSheet,
  ),
  'entry-sheet': lateSheet(
    async () => (await import('@/features/explorer/entry-sheet')).EntrySheet,
  ),
  'explained-sheet': lateSheet(
    async () => (await import('@/explained/explained-sheet')).ExplainedSheet,
  ),
  'file-sheet': lateSheet(async () => (await import('@/features/files/file-sheet')).FileSheet),
  'folder-sheet': lateSheet(
    async () => (await import('@/features/folders/folder-sheet')).FolderSheet,
  ),
  'fork-sheet': lateSheet(
    async () => (await import('@/features/agents/forks/fork-sheet')).ForkSheet,
  ),
  'found-file-sheet': lateSheet(
    async () => (await import('@/features/files/search/found-file-sheet')).FoundFileSheet,
  ),
  'gallery-sheet': lateSheet(
    async () => (await import('@/features/gallery/gallery-sheet')).GallerySheet,
  ),
  'group-sheet': lateSheet(async () => (await import('@/features/files/group-sheet')).GroupSheet),
  'hub-address-sheet': lateSheet(
    async () => (await import('@/features/settings/hub-address-sheet')).HubAddressSheet,
  ),
  'job-sheet': lateSheet(async () => (await import('@/features/jobs/job-sheet')).JobSheet),
  'join-project-sheet': lateSheet(
    async () => (await import('@/features/agents/projects/join-project-sheet')).JoinProjectSheet,
  ),
  'hand-over-sheet': lateSheet(
    async () => (await import('@/features/agents/hand-over/hand-over-sheet')).HandOverSheet,
  ),
  'later-sheet': lateSheet(async () => (await import('@/features/later/later-sheet')).LaterSheet),
  'everything-sheet': lateSheet(
    async () => (await import('@/features/agents/everything/everything-sheet')).EverythingSheet,
  ),
  'step-guard-sheet': lateSheet(
    async () => (await import('@/features/agents/dangers/step-guard-sheet')).StepGuardSheet,
  ),
  'letter-sheet': lateSheet(
    async () => (await import('@/features/agents/sessions/letters/letter-sheet')).LetterSheet,
  ),
  'mac-address-sheet': lateSheet(
    async () => (await import('@/features/devices/mac-address-sheet')).MacAddressSheet,
  ),
  'menu-sheet': MenuSheet,
  'move-session-sheet': lateSheet(
    async () => (await import('@/features/agents/projects/move-session-sheet')).MoveSessionSheet,
  ),
  'new-project-sheet': lateSheet(
    async () => (await import('@/features/agents/projects/new-project-sheet')).NewProjectSheet,
  ),
  'project-folder-sheet': lateSheet(
    async () =>
      (await import('@/features/agents/projects/project-folder-sheet')).ProjectFolderSheet,
  ),
  'note-text-sheet': lateSheet(
    async () => (await import('@/features/notes/note-text-sheet')).NoteTextSheet,
  ),
  'artifact-filter-sheet': lateSheet(
    async () =>
      (await import('@/features/agents/artifacts/artifact-filter-sheet')).ArtifactFilterSheet,
  ),
  'session-filter-sheet': lateSheet(
    async () => (await import('@/features/agents/search/session-filter-sheet')).SessionFilterSheet,
  ),
  'notification-filter-sheet': lateSheet(
    async () =>
      (await import('@/features/notifications/notification-filter-sheet')).NotificationFilterSheet,
  ),
  'notification-rule-sheet': lateSheet(
    async () =>
      (await import('@/features/notifications/notification-rule-sheet')).NotificationRuleSheet,
  ),
  'notification-sheet': lateSheet(
    async () => (await import('@/features/notifications/notification-sheet')).NotificationSheet,
  ),
  'export-sheet': lateSheet(
    async () => (await import('@/features/agents/sessions/export-sheet')).ExportSheet,
  ),
  'page-sheet': lateSheet(async () => (await import('@/features/pages/page-sheet')).PageSheet),
  'picker-sheet': PickerSheet,
  'place-sheet': lateSheet(async () => (await import('@/features/devices/place-sheet')).PlaceSheet),
  'presence-sheet': lateSheet(
    async () => (await import('@/features/devices/presence-sheet')).PresenceSheet,
  ),
  'project-name-sheet': lateSheet(
    async () => (await import('@/features/agents/projects/project-name-sheet')).ProjectNameSheet,
  ),
  'publish-sheet': lateSheet(
    async () => (await import('@/features/agents/publish/publish-sheet')).PublishSheet,
  ),
  'pull-comment-sheet': lateSheet(
    async () => (await import('@/features/agents/pulls/pull-comment-sheet')).PullCommentSheet,
  ),
  'agent-note-sheet': lateSheet(
    async () => (await import('@/features/agents/instructions/agent-note-sheet')).AgentNoteSheet,
  ),
  'instructions-sheet': lateSheet(
    async () =>
      (await import('@/features/agents/instructions/instructions-sheet')).InstructionsSheet,
  ),
  'queued-message-sheet': lateSheet(
    async () => (await import('@/features/agents/queue/queued-message-sheet')).QueuedMessageSheet,
  ),
  'quote-sheet': lateSheet(
    async () => (await import('@/features/agents/text/quote/quote-sheet')).QuoteSheet,
  ),
  'rule-sheet': lateSheet(async () => (await import('@/features/rules/rule-sheet')).RuleSheet),
  'session-name-sheet': lateSheet(
    async () => (await import('@/features/agents/organize/session-name-sheet')).SessionNameSheet,
  ),
  'template-sheet': lateSheet(
    async () => (await import('@/features/agents/start/templates/template-sheet')).TemplateSheet,
  ),
  'rewind-sheet': lateSheet(
    async () => (await import('@/features/agents/rewind/rewind-sheet')).RewindSheet,
  ),
  'session-room-sheet': lateSheet(
    async () => (await import('@/features/agents/steering/session-room-sheet')).SessionRoomSheet,
  ),
  'session-settings-sheet': lateSheet(
    async () =>
      (await import('@/features/agents/steering/session-settings-sheet')).SessionSettingsSheet,
  ),
  'share-sheet': lateSheet(async () => (await import('@/features/share/share-sheet')).ShareSheet),
  'shortcuts-sheet': lateSheet(
    async () => (await import('@/keyboard/shortcuts-sheet')).ShortcutsSheet,
  ),
  'tab-order-sheet': lateSheet(
    async () => (await import('@/navigation/tab-order-sheet')).TabOrderSheet,
  ),
  'take-back-sheet': lateSheet(
    async () => (await import('@/features/agents/take-back/take-back-sheet')).TakeBackSheet,
  ),
  'tag-sheet': lateSheet(async () => (await import('@/features/tags/tag-sheet')).TagSheet),
  'terminal-folder-sheet': lateSheet(
    async () => (await import('@/features/terminals/terminal-folder-sheet')).TerminalFolderSheet,
  ),
  'terminal-options-sheet': lateSheet(
    async () => (await import('@/features/terminals/terminal-options-sheet')).TerminalOptionsSheet,
  ),
  'terminals-sheet': lateSheet(
    async () => (await import('@/features/terminals/terminals-sheet')).TerminalsSheet,
  ),
  'trusted-apps-sheet': lateSheet(
    async () => (await import('@/features/clipboard/trusted-apps-sheet')).TrustedAppsSheet,
  ),
  'update-sheet': lateSheet(async () => (await import('@/releases/update-sheet')).UpdateSheet),
  'upload-into-sheet': lateSheet(
    async () => (await import('@/features/explorer/upload-into-sheet')).UploadIntoSheet,
  ),
  'upload-sheet': lateSheet(
    async () => (await import('@/features/files/upload-sheet')).UploadSheet,
  ),
  'who-answers-sheet': lateSheet(
    async () => (await import('@/features/agents/questions/who-answers-sheet')).WhoAnswersSheet,
  ),
};

export function AppSheets() {
  return <SheetHost sheets={sheets} around={PartsOfSheet} />;
}
