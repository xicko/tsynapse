import { t } from '@lingui/core/macro';
import { useEffect, useRef, useState } from 'react';
import { Platform } from 'react-native';

import { chooseFiles, chooseFolder } from './on-device/sources';
import type { ChosenFile, ChosenFolder } from './on-device/types';

const tellsWhenClosed = Platform.OS !== 'web';

export function useChosenFiles(first: readonly ChosenFile[]) {
  const [files, setFiles] = useState(first);
  const [opening, setOpening] = useState(false);
  const [problem, setProblem] = useState<string>();
  const unsent = useRef<ReadonlySet<ChosenFile>>(new Set(first));
  const closed = useRef(false);

  useEffect(() => {
    closed.current = false;
    return () => {
      closed.current = true;
      for (const file of unsent.current) file.discard();
    };
  }, []);

  const add = (more: readonly ChosenFile[]) => {
    if (closed.current) {
      for (const file of more) file.discard();
      return;
    }
    unsent.current = new Set([...unsent.current, ...more]);
    setProblem(undefined);
    setFiles((known) => [...known, ...more]);
  };
  const addFolder = ({ files: inside, problem: found }: ChosenFolder) => {
    add(inside);
    if (found) setProblem(found);
  };
  const open = async () => {
    setOpening(true);
    setProblem(undefined);
    try {
      add(await chooseFiles({ multiple: true }));
    } catch {
      setProblem(t`Could not open the files.`);
    } finally {
      setOpening(false);
    }
  };
  const pickFolder = chooseFolder;
  const openFolder = pickFolder
    ? () => {
        setOpening(tellsWhenClosed);
        pickFolder()
          .then(addFolder)
          .catch(() => setProblem(t`Could not open the folder.`))
          .finally(() => setOpening(false));
      }
    : undefined;
  const remove = (gone: readonly ChosenFile[]) => {
    const left = new Set(gone);
    unsent.current = new Set([...unsent.current].filter((file) => !left.has(file)));
    for (const file of gone) file.discard();
    setFiles((known) => known.filter((file) => !left.has(file)));
  };
  const send = (): boolean => {
    unsent.current = new Set();
    return !closed.current;
  };
  return { files, opening, problem, setProblem, add, open, openFolder, remove, send };
}
