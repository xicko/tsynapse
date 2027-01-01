import type { paths } from '@tsynapse/api';

export type Guard = 'question' | 'undo' | { readonly unasked: string };

type Path = keyof paths;
type Deleted = { [P in Path]: paths[P] extends { delete: object } ? P : never }[Path];
type Ending = Extract<
  Path,
  | `${string}-deletions`
  | `${string}/stop`
  | `${string}/merge`
  | `${string}/remove-worktree`
  | `${string}/take-back`
  | `${string}/take-all-back`
  | '/explorer/jobs'
>;

export type Destroying = `DELETE ${Deleted}` | `POST ${Ending}`;

export const guards: Readonly<Record<Destroying, Guard>> = {
  'DELETE /agent-approval-rules/{ruleId}': { unasked: 'The command only asks again' },
  'DELETE /agent-approvals/{approvalId}/decision': {
    unasked: 'The question can be answered again',
  },
  'DELETE /agent-notes/{name}': 'question',
  'DELETE /agent-pause': { unasked: 'The agents continue' },
  'DELETE /agent-sessions/{sessionId}': 'question',
  'DELETE /agent-sessions/{sessionId}/allowance': { unasked: 'It can be set again' },
  'DELETE /agent-sessions/{sessionId}/goal': { unasked: 'It can be typed again' },
  'DELETE /agent-sessions/{sessionId}/loops/{loopId}': {
    unasked: 'One message sets the loop again',
  },
  'DELETE /agent-sessions/{sessionId}/messages/{messageId}': {
    unasked: 'Its text can be kept as a draft',
  },
  'DELETE /agent-sessions/{sessionId}/sites/{port}/views': { unasked: 'It can be opened again' },
  'DELETE /agent-sessions/{sessionId}/without-checks': {
    unasked: 'The agent only asks again',
  },
  'DELETE /agent-templates/{templateId}': 'undo',
  'DELETE /clips': 'question',
  'DELETE /devices/{deviceId}/access': 'question',
  'DELETE /clips/pins/{pinId}': 'undo',
  'DELETE /clips/{clipId}': 'undo',
  'DELETE /consents/{consentId}': { unasked: 'The computer can ask the phone again' },
  'DELETE /devices/{deviceId}/bark': 'question',
  'DELETE /devices/{deviceId}/mock-location': { unasked: 'It can be started again' },
  'DELETE /devices/{deviceId}/packages': 'question',
  'DELETE /devices/{deviceId}/push-tokens/{provider}': { unasked: 'The app sends it again' },
  'DELETE /devices/{deviceId}/ring': { unasked: 'It stops the noise' },
  'DELETE /explorer/jobs/{jobId}': {
    unasked: 'What is whole stays, and the rest can be copied again',
  },
  'DELETE /explorer/servers/{placeId}': 'question',
  'DELETE /file-arrivals': 'question',
  'DELETE /file-offers/{offerId}': { unasked: 'Only the sender of the file withdraws it' },
  'DELETE /file-groups/{groupId}': { unasked: 'The app deletes groups with /file-deletions' },
  'DELETE /files/{fileId}': 'question',
  'DELETE /folders/{folderId}': 'question',
  'DELETE /jobs/{jobId}': 'question',
  'DELETE /nodes/{nodeId}': 'question',
  'DELETE /nodes/{nodeId}/trust/{capability}': {
    unasked: 'It asks only where agents or terminals end with it',
  },
  'DELETE /agent-projects/{projectId}/pull-requests/{number}/merge-when-ready': {
    unasked: 'The same switch turns it on again',
  },
  'DELETE /agent-projects/{projectId}/pull-requests/{number}/repair-by-itself': {
    unasked: 'The same switch turns it on again',
  },
  'DELETE /camera-views/{viewId}': { unasked: 'It can be opened again' },
  'DELETE /notes/{noteId}': 'undo',
  'DELETE /notification-rules/{ruleId}': 'undo',
  'DELETE /notifications/{notificationId}': 'undo',
  'DELETE /rules/{ruleId}': 'undo',
  'DELETE /screens/{screenId}': { unasked: 'It can be opened again' },
  'DELETE /simulated-phones/{sessionId}': { unasked: 'The agent can start it again' },
  'DELETE /tags/{tagId}': 'undo',
  'DELETE /terminals/{terminalId}': 'question',
  'DELETE /test-phones/{deviceId}': { unasked: 'It can be allowed again' },
  'DELETE /test-phones/{deviceId}/use': { unasked: 'The agent can take it again' },
  'DELETE /tmux-sessions/{nodeId}/{sessionId}': 'question',
  'DELETE /uploads/{uploadId}': {
    unasked: 'The row of the transfer asks, and the app also clears up after itself',
  },
  'POST /agent-projects/{projectId}/merge': 'question',
  'POST /agents/stop': 'question',
  'POST /agent-sessions/{sessionId}/remove-worktree': 'question',
  'POST /agent-sessions/{sessionId}/stop': 'question',
  'POST /agent-sessions/{sessionId}/take-all-back': {
    unasked: 'Its sheet shows every change first, and one press brings them back',
  },
  'POST /agent-sessions/{sessionId}/take-back': {
    unasked: 'Its sheet shows every change first, and the same press brings them back',
  },
  'POST /devices/{deviceId}/running-programs/stop': 'question',
  'POST /explorer/jobs': { unasked: 'The trash gives it back, and only deleting for ever asks' },
  'POST /file-deletions': 'question',
  'POST /jobs/{jobId}/runs/{runId}/stop': 'question',
  'POST /agent-projects/{projectId}/pull-requests/{number}/merge': 'question',
  'POST /notification-deletions': 'undo',
};
