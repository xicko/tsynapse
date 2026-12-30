import { ConfirmSheet, MenuSheet } from '@tsynapse/ui';
import { PickerSheet } from '@tsynapse/ui/dates/picker-sheet';
import { ComboboxSheet } from '@tsynapse/ui/fields/combobox-sheet';
import { SheetHost } from '@tsynapse/ui/sheets';

import { ConnectionSheet } from '@/events/connection-sheet';
import { ExplainedSheet } from '@/explained/explained-sheet';
import { TrustedAppsSheet } from '@/features/clipboard/trusted-apps-sheet';
import { AddDeviceSheet } from '@/features/connect/add-device-sheet';
import { AdbPortSheet } from '@/features/devices/adb-port-sheet';
import { CharacterSheet } from '@/features/devices/characters/character-sheet';
import { DeviceNameSheet } from '@/features/devices/device-name-sheet';
import { MacAddressSheet } from '@/features/devices/mac-address-sheet';
import { PlaceSheet } from '@/features/devices/place-sheet';
import { PresenceSheet } from '@/features/devices/presence-sheet';
import { EntryNameSheet } from '@/features/explorer/entry-name-sheet';
import { EntrySheet } from '@/features/explorer/entry-sheet';
import { LastChangesSheet } from '@/features/explorer/last-changes-sheet';
import { ServerKeySheet } from '@/features/explorer/server-key-sheet';
import { ServerSheet } from '@/features/explorer/server-sheet';
import { TakenNameSheet } from '@/features/explorer/taken-name-sheet';
import { UploadIntoSheet } from '@/features/explorer/upload-into-sheet';
import { FileSheet } from '@/features/files/file-sheet';
import { FoundFileSheet } from '@/features/files/search/found-file-sheet';
import { GroupSheet } from '@/features/files/group-sheet';
import { UploadSheet } from '@/features/files/upload-sheet';
import { FolderSheet } from '@/features/folders/folder-sheet';
import { JobSheet } from '@/features/jobs/job-sheet';
import { AlwaysSheet } from '@/features/agents/always/always-sheet';
import { ArtifactFilterSheet } from '@/features/agents/artifacts/artifact-filter-sheet';
import { HandOverSheet } from '@/features/agents/hand-over/hand-over-sheet';
import { LaterSheet } from '@/features/later/later-sheet';
import { AddComputerSheet } from '@/features/nodes/add-computer-sheet';
import { NoteTextSheet } from '@/features/notes/note-text-sheet';
import { CameraFolderSheet } from '@/features/services/camera/camera-folder-sheet';
import { SessionFilterSheet } from '@/features/agents/search/session-filter-sheet';
import { NotificationFilterSheet } from '@/features/notifications/notification-filter-sheet';
import { NotificationRuleSheet } from '@/features/notifications/notification-rule-sheet';
import { NotificationSheet } from '@/features/notifications/notification-sheet';
import { AdbHelpSheet } from '@/features/remote/adb-help-sheet';
import { AdbPairSheet } from '@/features/remote/pair-sheet';
import { CommandHistorySheet } from '@/features/remote/command-history-sheet';
import { ForkSheet } from '@/features/agents/forks/fork-sheet';
import { AskOpinionSheet } from '@/features/agents/opinions/ask-opinion-sheet';
import { TemplateSheet } from '@/features/agents/start/templates/template-sheet';
import { SessionNameSheet } from '@/features/agents/organize/session-name-sheet';
import { JoinProjectSheet } from '@/features/agents/projects/join-project-sheet';
import { MoveSessionSheet } from '@/features/agents/projects/move-session-sheet';
import { NewProjectSheet } from '@/features/agents/projects/new-project-sheet';
import { ProjectFolderSheet } from '@/features/agents/projects/project-folder-sheet';
import { ProjectNameSheet } from '@/features/agents/projects/project-name-sheet';
import { PullCommentSheet } from '@/features/agents/pulls/pull-comment-sheet';
import { PublishSheet } from '@/features/agents/publish/publish-sheet';
import { WhoAnswersSheet } from '@/features/agents/questions/who-answers-sheet';
import { AgentNoteSheet } from '@/features/agents/instructions/agent-note-sheet';
import { InstructionsSheet } from '@/features/agents/instructions/instructions-sheet';
import { QueuedMessageSheet } from '@/features/agents/queue/queued-message-sheet';
import { LetterSheet } from '@/features/agents/sessions/letters/letter-sheet';
import { SessionRoomSheet } from '@/features/agents/steering/session-room-sheet';
import { StepGuardSheet } from '@/features/agents/dangers/step-guard-sheet';
import { EverythingSheet } from '@/features/agents/everything/everything-sheet';
import { SessionSettingsSheet } from '@/features/agents/steering/session-settings-sheet';
import { RewindSheet } from '@/features/agents/rewind/rewind-sheet';
import { TakeBackSheet } from '@/features/agents/take-back/take-back-sheet';
import { QuoteSheet } from '@/features/agents/text/quote/quote-sheet';
import { GallerySheet } from '@/features/gallery/gallery-sheet';
import { HubAddressSheet } from '@/features/settings/hub-address-sheet';
import { RuleSheet } from '@/features/rules/rule-sheet';
import { TagSheet } from '@/features/tags/tag-sheet';
import { TerminalFolderSheet } from '@/features/terminals/terminal-folder-sheet';
import { TerminalOptionsSheet } from '@/features/terminals/terminal-options-sheet';
import { TerminalsSheet } from '@/features/terminals/terminals-sheet';
import { ExportSheet } from '@/features/agents/sessions/export-sheet';
import { PageSheet } from '@/features/pages/page-sheet';
import { ShareSheet } from '@/features/share/share-sheet';
import { ShortcutsSheet } from '@/keyboard/shortcuts-sheet';
import { TabOrderSheet } from '@/navigation/tab-order-sheet';
import { UpdateSheet } from '@/releases/update-sheet';

import { PartsOfSheet } from './parts-of-sheet';

export const sheets = {
  'adb-help-sheet': AdbHelpSheet,
  'adb-pair-sheet': AdbPairSheet,
  'adb-port-sheet': AdbPortSheet,
  'add-computer-sheet': AddComputerSheet,
  'add-device-sheet': AddDeviceSheet,
  'always-sheet': AlwaysSheet,
  'ask-opinion-sheet': AskOpinionSheet,
  'character-sheet': CharacterSheet,
  'combobox-sheet': ComboboxSheet,
  'command-history-sheet': CommandHistorySheet,
  'confirm-sheet': ConfirmSheet,
  'connection-sheet': ConnectionSheet,
  'device-name-sheet': DeviceNameSheet,
  'camera-folder-sheet': CameraFolderSheet,
  'explained-sheet': ExplainedSheet,
  'entry-name-sheet': EntryNameSheet,
  'entry-sheet': EntrySheet,
  'server-key-sheet': ServerKeySheet,
  'server-sheet': ServerSheet,
  'taken-name-sheet': TakenNameSheet,
  'last-changes-sheet': LastChangesSheet,
  'file-sheet': FileSheet,
  'folder-sheet': FolderSheet,
  'fork-sheet': ForkSheet,
  'found-file-sheet': FoundFileSheet,
  'gallery-sheet': GallerySheet,
  'group-sheet': GroupSheet,
  'hub-address-sheet': HubAddressSheet,
  'job-sheet': JobSheet,
  'join-project-sheet': JoinProjectSheet,
  'hand-over-sheet': HandOverSheet,
  'later-sheet': LaterSheet,
  'everything-sheet': EverythingSheet,
  'step-guard-sheet': StepGuardSheet,
  'letter-sheet': LetterSheet,
  'mac-address-sheet': MacAddressSheet,
  'menu-sheet': MenuSheet,
  'move-session-sheet': MoveSessionSheet,
  'new-project-sheet': NewProjectSheet,
  'project-folder-sheet': ProjectFolderSheet,
  'note-text-sheet': NoteTextSheet,
  'artifact-filter-sheet': ArtifactFilterSheet,
  'session-filter-sheet': SessionFilterSheet,
  'notification-filter-sheet': NotificationFilterSheet,
  'notification-rule-sheet': NotificationRuleSheet,
  'notification-sheet': NotificationSheet,
  'export-sheet': ExportSheet,
  'page-sheet': PageSheet,
  'picker-sheet': PickerSheet,
  'place-sheet': PlaceSheet,
  'presence-sheet': PresenceSheet,
  'project-name-sheet': ProjectNameSheet,
  'publish-sheet': PublishSheet,
  'pull-comment-sheet': PullCommentSheet,
  'agent-note-sheet': AgentNoteSheet,
  'instructions-sheet': InstructionsSheet,
  'queued-message-sheet': QueuedMessageSheet,
  'quote-sheet': QuoteSheet,
  'rule-sheet': RuleSheet,
  'session-name-sheet': SessionNameSheet,
  'session-room-sheet': SessionRoomSheet,
  'session-settings-sheet': SessionSettingsSheet,
  'share-sheet': ShareSheet,
  'shortcuts-sheet': ShortcutsSheet,
  'tab-order-sheet': TabOrderSheet,
  'rewind-sheet': RewindSheet,
  'take-back-sheet': TakeBackSheet,
  'tag-sheet': TagSheet,
  'template-sheet': TemplateSheet,
  'terminal-folder-sheet': TerminalFolderSheet,
  'terminal-options-sheet': TerminalOptionsSheet,
  'terminals-sheet': TerminalsSheet,
  'trusted-apps-sheet': TrustedAppsSheet,
  'update-sheet': UpdateSheet,
  'upload-into-sheet': UploadIntoSheet,
  'upload-sheet': UploadSheet,
  'who-answers-sheet': WhoAnswersSheet,
};

export function AppSheets() {
  return <SheetHost sheets={sheets} around={PartsOfSheet} />;
}
