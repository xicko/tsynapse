import { useEffect } from 'react';
import { View } from 'react-native';

import type { ReaderViewProps } from '../view/document/reader-types';

let latest: ReaderViewProps | undefined;

export function FakeReaderView(props: ReaderViewProps) {
  useEffect(() => {
    latest = props;
  });
  return <View accessible aria-label={`Pages of ${props.label}`} />;
}

export function reader(): ReaderViewProps {
  if (!latest) throw new Error('No document is shown yet');
  return latest;
}
