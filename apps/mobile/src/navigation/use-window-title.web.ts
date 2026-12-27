import { useEffect } from 'react';

export function useWindowTitle(title: string | undefined, isShown: boolean) {
  useEffect(() => {
    if (isShown && title) document.title = `${title} · tsynapse`;
  }, [title, isShown]);
}
