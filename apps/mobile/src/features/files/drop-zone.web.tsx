import { DropHint } from './drop-hint.web';
import type { DropZoneProps } from './drop-zone';
import { chosenAs } from './on-device/sources.web';
import { useDropped } from './on-device/use-dropped';
import { usePastedFiles } from './on-device/use-pasted-files';

const fitting = { position: 'relative' } as const;

const always = () => true;

export function DropZone({ onFiles, onRefused, children }: DropZoneProps) {
  usePastedFiles(onFiles, always);
  const { isOver, area } = useDropped({
    onDropped: ({ files, problem }) => {
      if (files.length > 0) onFiles(files.map(chosenAs));
      if (problem) onRefused(problem);
    },
  });

  return (
    <div style={fitting} {...area}>
      {children}
      {isOver ? <DropHint /> : null}
    </div>
  );
}
