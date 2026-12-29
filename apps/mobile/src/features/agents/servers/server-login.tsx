import { t } from '@lingui/core/macro';
import type { AgentProvider } from '@tsynapse/api';
import { Button, Text, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { failureMessage } from '@/hub/failure';

import { useBeginLogin, useFinishLogin } from './login-queries';

type ServerLoginProps = { readonly name: string; readonly place: AgentProvider };

export function ServerLogin({ name, place }: ServerLoginProps) {
  const [address, setAddress] = useState('');
  const begin = useBeginLogin(place);
  const finish = useFinishLogin(place);
  const login = begin.data;
  const typed = address.trim();
  const start = () => {
    setAddress('');
    finish.reset();
    begin.mutate(name);
  };
  const submit = () => {
    if (login && typed !== '' && !finish.isPending) {
      finish.mutate({ loginId: login.id, address: typed });
    }
  };
  return (
    <YStack gap="$3">
      <Button
        look={login ? 'secondary' : 'primary'}
        self="flex-start"
        busy={begin.isPending}
        disabled={finish.isPending}
        onPress={start}
      >
        {login ? t`Begin again` : t`Log in`}
      </Button>
      {login ? (
        <>
          <Text fontSize="$2">
            {t`If the last page opens, the login is done, so check again. If not, copy its address and paste it here.`}
          </Text>
          <TextField
            label={t`Address of the last page`}
            placeholder="http://localhost:…"
            error={finish.error ? failureMessage(finish.error) : undefined}
            value={address}
            onChangeText={setAddress}
            onSubmitEditing={submit}
            inputMode="url"
            returnKeyType="go"
            autoCorrect={false}
            autoComplete="off"
            autoCapitalize="none"
          />
          <Button look="primary" busy={finish.isPending} disabled={typed === ''} onPress={submit}>
            {t`Finish the login`}
          </Button>
        </>
      ) : null}
    </YStack>
  );
}
