import { t } from '@lingui/core/macro';
import { ChoiceGroup, TextField } from '@tsynapse/ui';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import { Fold } from '@tsynapse/ui/show/fold';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { kindIn, type ServerDraft, type ServerKind } from './server-draft';

export type FieldOfServer = 'folder' | 'host' | 'login' | 'name' | 'password' | 'port';

const kinds = [
  { value: 'smb', label: 'SMB' },
  { value: 'sftp', label: 'SFTP' },
] as const satisfies readonly { readonly value: ServerKind; readonly label: string }[];

const isFor: Readonly<Record<ServerKind, string>> = {
  smb: t`For a NAS and shared folders of Windows.`,
  sftp: t`For every server with SSH.`,
};

const withoutPassword: Readonly<Record<ServerKind, string>> = {
  smb: t`Without a user name you are a guest.`,
  sftp: t`Without a password, the SSH keys of the computer count.`,
};

const highestPort = 65_535;
const asTyped = { autoCapitalize: 'none', autoCorrect: false, autoComplete: 'off' } as const;

export type FieldsProps = {
  readonly draft: ServerDraft;
  readonly problems: Partial<Record<FieldOfServer, string>>;
  readonly onChange: (part: Partial<ServerDraft>, ...fields: readonly FieldOfServer[]) => void;
};

type LoginProps = FieldsProps & { readonly hint?: string | undefined };

export function LoginFields({ draft, problems, onChange, hint }: LoginProps) {
  return (
    <>
      <TextField
        label={t`User name`}
        {...asTyped}
        value={draft.login}
        error={problems.login}
        maxLength={256}
        onChangeText={(login) => onChange({ login }, 'login', 'password')}
      />
      <SecretField
        label={t`Password`}
        hint={hint}
        value={draft.password}
        error={problems.password}
        autoComplete="off"
        maxLength={1_024}
        onChangeText={(password) => onChange({ password }, 'password')}
      />
    </>
  );
}

export function NameField({ draft, problems, onChange }: FieldsProps) {
  return (
    <TextField
      label={t`Name`}
      value={draft.name}
      error={problems.name}
      autoComplete="off"
      maxLength={100}
      onChangeText={(name) => onChange({ name }, 'name')}
    />
  );
}

export function NewServerFields(props: FieldsProps) {
  const { draft, problems, onChange } = props;
  const [wantsMore, setWantsMore] = useState(false);
  const isWrongBelow = [problems.folder, problems.port, problems.name].some(Boolean);
  return (
    <>
      <ChoiceGroup<ServerKind>
        label={t`Kind`}
        choices={kinds}
        selected={draft.kind}
        hint={isFor[draft.kind]}
        onSelect={(kind) => onChange({ kind }, 'host', 'password')}
      />
      <TextField
        label={t`Address`}
        {...asTyped}
        inputMode="url"
        placeholder="nas.local"
        value={draft.address}
        error={problems.host}
        maxLength={1_000}
        onChangeText={(address) => {
          const kind = kindIn(address);
          onChange({ address, ...(kind ? { kind } : {}) }, 'host');
        }}
      />
      <LoginFields {...props} hint={withoutPassword[draft.kind]} />
      <Fold head={t`More`} open={wantsMore || isWrongBelow} onToggle={setWantsMore}>
        <YStack gap="$4">
          <NumberField
            label={t`Port`}
            value={draft.port}
            error={problems.port}
            least={1}
            most={highestPort}
            canBeEmpty
            onChange={(port) => onChange({ port }, 'port', 'host')}
          />
          <TextField
            label={t`Folder`}
            {...asTyped}
            value={draft.folder}
            error={problems.folder}
            maxLength={4_096}
            onChangeText={(folder) => onChange({ folder }, 'folder')}
          />
          <NameField {...props} />
        </YStack>
      </Fold>
    </>
  );
}
