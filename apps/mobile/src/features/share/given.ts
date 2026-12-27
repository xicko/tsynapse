import type { Api } from '@tsynapse/api';
import { tsynapseNative, type PickedDocument } from 'tsynapse-native';

import { addToDraft } from '@/drafts/use-draft';
import { contentAt } from '@/features/agents/attachments/on-device/content';
import type { Picked } from '@/features/agents/attachments/on-device/types';
import { attach } from '@/features/agents/attachments/uploads';
import { startHref } from '@/features/agents/agent-routes';
import { openSession } from '@/features/agents/open-agent';
import { openAskBox, questionDraft } from '@/features/agents/questions/ask-box-store';
import { sessionDraft } from '@/features/agents/sessions/session-draft';
import { startDraft } from '@/features/agents/start/start-draft';
import { isShareable } from '@/features/clipboard/clip-picture';
import { chosenFrom } from '@/features/files/on-device/picked-file';
import { openUploadSheet } from '@/features/files/open-upload-sheet';
import { chatDraft } from '@/features/notes/chat-draft';
import { linksOf } from '@/features/notes/note-parts';
import { largestPicture } from '@/hub/picture-request';
import { openPage } from '@/navigation/places';

export type Given = {
  readonly files: readonly PickedDocument[];
  readonly text: string;
  readonly words: string;
  readonly isCut: boolean;
  readonly caption: string;
};

type Hub = { readonly api: Api; readonly hubUrl: string };

function pickedFrom({ uri, name, mediaType, sizeBytes }: PickedDocument): Picked {
  return {
    name,
    content: {
      ...contentAt(uri, mediaType ?? undefined),
      sizeBytes,
      discard: () => void tsynapseNative.documents?.putDown(uri),
    },
  };
}

export function pageIn({ files, text }: Given): string | undefined {
  return files.length > 0 ? undefined : linksOf(text)[0];
}

export function pictureIn({ files }: Given): PickedDocument | undefined {
  const [only, ...others] = files;
  if (!only || others.length > 0) return undefined;
  const fits = isShareable(only.mediaType ?? '') && only.sizeBytes <= largestPicture;
  return fits ? only : undefined;
}

export function discardGiven({ files }: Given): void {
  for (const { uri } of files) void tsynapseNative.documents?.putDown(uri);
}

export function giveToDevices(hubUrl: string, { files, text }: Given): void {
  if (text) addToDraft(hubUrl, chatDraft(), text);
  openPage(files.length > 0 ? '/storage' : '/message');
  if (files.length > 0) openUploadSheet(files.map(chosenFrom));
}

function addTo(draft: string, { api, hubUrl }: Hub, given: Given): void {
  const text = [given.text, given.caption].filter(Boolean).join('\n');
  if (text) addToDraft(hubUrl, draft, text);
  if (given.files.length > 0) {
    attach({ api, draft: `${hubUrl}/${draft}`, initial: [] }, given.files.map(pickedFrom));
  }
}

export function askAbout(hub: Hub, given: Given): void {
  addTo(questionDraft, hub, given);
  openAskBox();
}

export function giveToAgent(hub: Hub, given: Given, sessionId?: string): void {
  addTo(sessionId === undefined ? startDraft() : sessionDraft(sessionId), hub, given);
  if (sessionId === undefined) openPage(startHref());
  else openSession(sessionId);
}
