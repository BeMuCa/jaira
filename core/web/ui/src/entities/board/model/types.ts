import type { Lane } from '@/entities/lane';

// One board of the project, as GET /api/boards lists them: today's first, which
// is called 'default'.
export interface Board {
  name: string;
  lanes: Lane[];
}
