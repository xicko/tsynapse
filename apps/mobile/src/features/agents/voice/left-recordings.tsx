import { useEffect } from 'react';

import { tidyUp } from './dictation';

export function LeftRecordings() {
  useEffect(tidyUp, []);
  return null;
}
