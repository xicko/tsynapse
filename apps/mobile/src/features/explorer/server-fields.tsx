import { t } from '@lingui/core/macro';
import { ChoiceGroup, Group, SwitchRow, TextField } from '@tsynapse/ui';
import { NumberField } from '@tsynapse/ui/fields/number-field';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import { Fold } from '@tsynapse/ui/show/fold';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { choosesEncryption, namedIn, type ServerDraft, type ServerKind } from './server-draft';

export type FieldOfServer = 'folder' | 'host' | 'login' | 'name' | 'password' | 'port';

const kinds = [
  { value: 'smb', label: 'SMB' },
  { value: 'sftp', label: 'SFTP' },
  { value: 'webdav', label: t`WebDAV` },
  { value: 'ftp', label: 'FTP' },
] satisfies readonly { readonly value: ServerKind; readonly label: string }[];

const isFor: Readonly<Record<ServerKind, string>> = {
  smb: t`For a NAS and shared folders of Windows.`,
  sftp: t`For every server with SSH.`,
  webdav: t`For Nextcloud and many drives on the internet.`,
  ftp: t`For older servers.`,
};

const asAGuest = t`Without a user name you are a guest.`;
const withoutPassword: Readonly<Record<ServerKind, string>> = {
  smb: asAGuest,
  sftp: t`Without a password, the SSH keys of the computer count.`,
  webdav: asAGuest,
  ftp: asAGuest,
};

const highestPort = 65_535;
const asTyped = { autoCapitalize: 'none', autoCorrect: false, autoComplete: 'off' } as const;

export type FieldsProps = {
  readonly draft: ServerDraft;
  readonly problems: Partial<Record<FieldOfServer, string>>;
  readonly onChange: (part: Partial<ServerDraft>, ...fields: readonly FieldOfServer[]) => void;
};

type LoginProps = FieldsProps & { readonly hint: string };

function LoginFields({ draft, problems, onChange, hint }: LoginProps) {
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

function NameField({ draft, problems, onChange }: FieldsProps) {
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

function Encryption({ draft: { isEncrypted }, onChange }: FieldsProps) {
  return (
    <Group>
      <SwitchRow
        label={t`Encrypted`}
        icon="security"
        hint={isEncrypted ? undefined : t`Others can read the password and files.`}
        value={isEncrypted}
        onChange={(next) => onChange({ isEncrypted: next }, 'host', 'password')}
      />
    </Group>
  );
}

type ServerFieldsProps = FieldsProps & { readonly isNew: boolean };

export function ServerFields({ isNew, ...props }: ServerFieldsProps) {
  const { draft, problems, onChange } = props;
  const [wantsMore, setWantsMore] = useState(!isNew);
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
          onChange({ address, ...namedIn(address) }, 'host');
        }}
      />
      <LoginFields
        {...props}
        hint={isNew ? withoutPassword[draft.kind] : t`Leave it empty to keep the password.`}
      />
      {choosesEncryption(draft.kind) ? <Encryption {...props} /> : null}
      <Fold head={t`More`} open={wantsMore || isWrongBelow} onToggle={setWantsMore}>
        <YStack gap="$4">
          <NumberField
            label={t`Port`}
            value={draft.port}
            error={problems.port}
            least={1}
            most={highestPort}
            canBeEmpty
            isPlain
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
