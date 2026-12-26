import { Redirect } from 'expo-router';

export default function FoldersPage() {
  return <Redirect href="/storage?tab=folders" />;
}
