import { t } from '@lingui/core/macro';
import { Button, Reveal } from '@tsynapse/ui';
import { useRouter } from 'expo-router';
import { use } from 'react';

import { HasKeyboard } from '@/navigation/details/side';
import { useLate } from '@/time/use-late';

import { newsOf } from '../files/transfers/transfer-news';
import { useTransfers } from '../files/transfers/use-transfers';

import { BottomLine } from './bottom-line';

const quickWork = 700;

export function SendingLine({ deviceId }: { readonly deviceId: string }) {
  const router = useRouter();
  const isActive = use(HasKeyboard);
  const going = useTransfers().filter(
    ({ record }) => record.kind === 'upload' && record.recipientId === deviceId,
  );
  const news = newsOf(going, 0);
  const isLasting = useLate(news !== undefined, news ? quickWork : 0);
  const [first] = going;
  const name = first?.record.kind === 'upload' ? first.record.recipientName : undefined;
  const isShown = isActive && news !== undefined && isLasting;
  const showThem = () => router.navigate({ pathname: '/storage', params: { tab: 'sent' } });
  return (
    <Reveal open={isShown}>
      {isShown ? (
        <BottomLine title={news.text} detail={name && t`To ${name}`}>
          <Button onPress={showThem}>{t`Show`}</Button>
        </BottomLine>
      ) : null}
    </Reveal>
  );
}
