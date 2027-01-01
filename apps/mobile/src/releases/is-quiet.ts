import { coversPage, holdsTypedText } from '@tsynapse/ui';
import { getSheetStack } from '@tsynapse/ui/sheets';

import { useRecordingStore } from '@/features/agents/voice/recording-store';

import { isPageFree } from './is-page-free';

const pagesWithAKeyboard = ['/terminal', '/shell'];

const isRecording = (): boolean => Object.keys(useRecordingStore.getState().doing).length > 0;

export const isQuiet = (pathname: string): boolean =>
  !pagesWithAKeyboard.includes(pathname) &&
  !holdsTypedText() &&
  !isRecording() &&
  !coversPage() &&
  getSheetStack().length === 0 &&
  isPageFree();
