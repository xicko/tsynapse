import { t } from '@lingui/core/macro';
import { Paperclip } from '@tamagui/lucide-icons';
import { showToast } from '@tsynapse/ui';
import { useIsFocused } from 'expo-router';
import { use, useEffect, useEffectEvent, useRef } from 'react';

import { DropHint } from '@/components/drop-hint.web';
import { readPaste } from '@/features/files/on-device/pasted-files';
import { useDropped } from '@/features/files/on-device/use-dropped';
import { isCovered, isTyping } from '@/keyboard/free-keys';
import { HasKeyboard } from '@/navigation/details/side';

import type { AttachAreaProps } from './attach-area';
import { pickedFrom } from './on-device/pick.web';
import { attach } from './uploads';
import { usePlace } from './use-attachments';

const wholePage = {
  position: 'relative',
  display: 'flex',
  flexDirection: 'column',
  flex: 1,
  minWidth: 0,
  minHeight: 0,
} as const;

const areaMark = 'data-attach-area';
const areaOf = (target: EventTarget | null) =>
  target instanceof Element ? target.closest(`[${areaMark}]`) : null;

export function AttachArea({
  draftName,
  initial,
  to = t`your message`,
  closed = false,
  onlyInside = false,
  children,
}: AttachAreaProps) {
  const own = useRef<HTMLDivElement>(null);
  const place = usePlace(draftName, initial);
  const isFocused = useIsFocused();
  const hasKeyboard = use(HasKeyboard);

  const paste = useEffectEvent((event: ClipboardEvent) => {
    if (closed || event.defaultPrevented || !isFocused || isCovered()) return;
    const area = areaOf(event.target);
    if (area ? area !== own.current : onlyInside || !hasKeyboard) return;
    const files = readPaste(event.clipboardData, isTyping(event.target), new Date());
    if (files.length === 0) return;
    event.preventDefault();
    attach(place, files.map(pickedFrom));
  });
  useEffect(() => {
    const onPaste = (event: ClipboardEvent) => paste(event);
    document.addEventListener('paste', onPaste);
    return () => document.removeEventListener('paste', onPaste);
  }, []);

  const { isOver, area } = useDropped({
    mayTake: () => !closed && !isCovered(),
    onDropped: ({ files, problem }) => {
      if (files.length > 0) attach(place, files.map(pickedFrom));
      if (problem)
        showToast({ title: t`Not everything was added`, message: problem, tone: 'warning' });
    },
  });

  return (
    <div ref={own} {...{ [areaMark]: '' }} style={wholePage} {...area}>
      {children}
      {isOver ? <DropHint icon={Paperclip}>{t`Drop to add it to ${to}`}</DropHint> : null}
    </div>
  );
}
