import { t } from '@lingui/core/macro';

const notAllowed = t`Android does not allow it.`;
const holdsThisApp = t`This app keeps its own data there, so it stays closed.`;
const notThere = t`It is not there any more.`;
const badName = t`This name is not possible here.`;
const cannot = t`This phone cannot do that.`;

export const phoneReasons: Readonly<Record<string, string>> = {
  'A file and a folder have the same name.': t`A file and a folder have the same name there.`,
  'A folder cannot go into itself.': t`A folder cannot go into itself.`,
  'A link in an archive can lead anywhere.': t`Links in archives stay out, they can lead anywhere.`,
  'A name in the path is not allowed.': badName,
  'A whole place cannot be deleted.': t`A whole place cannot be deleted.`,
  'A whole place keeps its name.': t`A whole place keeps its name.`,
  'A whole place stays where it is.': t`A whole place stays where it is.`,
  'Android does not let the app in.': notAllowed,
  'It cannot be taken back any more.': t`This cannot be undone any more.`,
  'It cannot go to the trash.': t`It cannot go to the trash.`,
  'It is too large to show from the archive.': t`It is too large to show from here. Copy it out first.`,
  'It is not a file.': t`It is not a file.`,
  'It is not a folder.': t`It is not a folder.`,
  'It is not there any more.': notThere,
  'It needs a folder to go to.': cannot,
  'It needs the time when the folder was read.': cannot,
  'It would become far too large.': t`It would become far too large, so it stays packed.`,
  'Names in this archive lead out of it.': t`Some names in it point outside of it, so this phone keeps it closed. A computer can open it.`,
  'No name in this archive can be used.': t`None of the names in it can be used here.`,
  'Nobody noted where it was.': t`Nobody noted where it was before.`,
  'Nothing can be changed inside of an archive.': t`Nothing can be changed inside an archive. Copy it out first.`,
  'The app may not see all files.': t`This app may not see all files yet.`,
  'The data of this app is closed.': holdsThisApp,
  'The data of this app is in there.': holdsThisApp,
  'The file changed since.': t`It changed since then, so it stays.`,
  'The file changed while it was copied.': t`It changed while it was copied.`,
  'The job is not there any more.': notThere,
  'The list is too old.': t`This folder has changed. Read it again.`,
  'The name is taken.': t`This name is taken here.`,
  'The path is too long.': t`The names of these folders are too long together.`,
  'The phone cannot do it.': cannot,
  'The place is not there any more.': t`This place is no longer connected.`,
  'The place takes no file of this size.': t`This place takes no file of this size.`,
  'There is no room left.': t`There is no free space left.`,
  'There is no trash here.': t`This place has no trash.`,
  'This archive holds too much for this phone.': t`It holds too much for this phone. A computer may open it.`,
  'This archive is damaged, or it is another kind of file.': t`It is damaged, or it is another kind of file.`,
  'This archive is locked with a password.': t`Unpack it with another app that asks for the password.`,
  'This name is in the archive twice.': t`This name is in the archive twice.`,
  'This phone cannot do it.': cannot,
  'This phone only unpacks a zip.': t`This phone only unpacks a zip.`,
};

const byCode: Readonly<Record<string, string>> = {
  'bad-name': badName,
  denied: notAllowed,
  missing: notThere,
};

export const reasonOfPhone = (code: string, reason: string): string =>
  phoneReasons[reason] ?? byCode[code] ?? cannot;
