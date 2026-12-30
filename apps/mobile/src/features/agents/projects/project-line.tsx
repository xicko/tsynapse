import { t } from '@lingui/core/macro';
import type { AgentProject, AgentSession } from '@tsynapse/api';
import { ChevronRight, Users } from '@tamagui/lucide-icons';
import { Button, endGoesBelow, Reveal, Text } from '@tsynapse/ui';
import { Line } from '@tsynapse/ui/show/line';
import { LoadingShape, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { View, XStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { revealHidden } from '@/components/plain-text';
import { useHasSidebar } from '@/navigation/layout-store';
import { useTellMissing } from '@/queries/missing-parts';

import { openProject } from '../open-agent';
import { useFoldingPart } from '../room/room-to-read';
import { useComputers } from '../use-computers';

import { computersText, namedComputers, ProjectComputers } from './project-computers';
import { useProject } from './project-queries';
import { crewText, hasOthers, isLoneSession } from './project-words';

type LineProps = { readonly project: AgentProject; readonly role: AgentSession['role'] };

function LineOfProject({ project, role }: LineProps) {
  const computers = namedComputers(project.computers, useComputers());
  const isNarrow = !useHasSidebar();
  const name = revealHidden(project.name);
  const place = role === 'worker' ? t`Worker of ${name}` : t`In ${name}`;
  const isManager = role === 'manager';
  const label = isManager
    ? [t`Manager of ${name}`, computersText(computers), crewText(project)]
    : [place];
  const about = label.filter(Boolean).join(', ');
  return (
    <>
      <PageColumn kind="text" px={0}>
        <Button
          look="ghost"
          width="100%"
          height="auto"
          minH="$true"
          px="$4"
          justify="flex-start"
          aria-label={t`About the project. ${about}`}
          onPress={() => openProject(project.id)}
        >
          <XStack flex={1} minW={0} items="center" gap="$3">
            {isManager ? (
              <XStack {...endGoesBelow} flex={1} minW={0} items="center" columnGap="$3">
                <ProjectComputers
                  computers={computers}
                  most={3}
                  areNamed={computers.length < 2 || !isNarrow}
                />
                <Text shrink={0} fontSize="$2" color="$textMuted">
                  {crewText(project)}
                </Text>
              </XStack>
            ) : (
              <Text flex={1} minW={0} text="left" fontSize="$2" color="$color" numberOfLines={1}>
                {place}
              </Text>
            )}
            <ChevronRight size="$icon.standard" color="$textFaint" />
          </XStack>
        </Button>
      </PageColumn>
      <Line />
    </>
  );
}

export function ProjectButton({ session }: { readonly session: AgentSession }) {
  const { projectId, role } = session;
  const { data: project } = useProject(projectId);
  if (!project || isLoneSession(project) || (role === 'manager' && !hasOthers(project)))
    return null;
  const about = revealHidden(project.name);
  return (
    <Button
      look="ghost"
      height="$true"
      px="$2"
      maxW="$width.short"
      icon={<Users size="$icon.standard" color="$textMuted" />}
      textProps={{ fontSize: '$2', color: '$textMuted' }}
      aria-label={t`About the project. ${about}`}
      onPress={() => openProject(project.id)}
    >
      {role === 'manager' ? crewText(project) : about}
    </Button>
  );
}

function AwaitedLine() {
  return (
    <LoadingShape label={t`Loading the project…`}>
      <PageColumn kind="text" px="$4">
        <View height="$true" justify="center">
          <SkeletonText size="$2" widest="28%" />
        </View>
      </PageColumn>
      <Line />
    </LoadingShape>
  );
}

export function ProjectLine({ session }: { readonly session: AgentSession }) {
  const { projectId, role } = session;
  const query = useProject(projectId);
  useTellMissing(query, t`project`);
  const project = query.data;
  const isWorthIt =
    project !== undefined && !isLoneSession(project) && (role !== 'manager' || hasOthers(project));
  const isAwaited = query.isLoading && role !== undefined;
  const { isShown, onLayout } = useFoldingPart('project', isWorthIt || isAwaited);
  return (
    <Reveal open={isShown}>
      <View onLayout={onLayout}>
        {project && isWorthIt ? (
          <LineOfProject project={project} role={role} />
        ) : isAwaited ? (
          <AwaitedLine />
        ) : null}
      </View>
    </Reveal>
  );
}
