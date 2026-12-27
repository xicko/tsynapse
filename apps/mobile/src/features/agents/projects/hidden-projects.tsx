import { EyeOff } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';

import { useAwaited } from '@/queries/awaited-parts';
import { LatePart } from '@/queries/late-part';

import { openProject } from '../open-agent';
import { revealHidden } from '../text/plain-text';

import { useHiddenProjects } from './project-queries';
import { countOf } from './project-words';

export function HiddenProjects() {
  const { data: projects = [], isLoading } = useHiddenProjects(true);
  useAwaited(isLoading);
  return (
    <LatePart
      isHere={projects.length > 0}
      label="Hidden projects"
      detail={`Show ${countOf(projects.length, 'project')}`}
      icon={EyeOff}
      pb="$4"
    >
      <Section label="Hidden projects">
        <Group>
          {projects.map(({ id, name, workers, others, manager }) => (
            <Row
              key={id}
              title={revealHidden(name)}
              detail={countOf(workers.total + others.total + (manager ? 1 : 0), 'conversation')}
              onPress={() => openProject(id)}
            />
          ))}
        </Group>
      </Section>
    </LatePart>
  );
}
