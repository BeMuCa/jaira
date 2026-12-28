import type { IconName } from '@/shared/ui/Icon.svelte';

const KIND: Record<string, IconName> = { human: 'user', terminal: 'check', parking: 'pause' };

// The icon of a lane: a work lane says whether an agent works it.
export const laneIcon = (lane: { kind: string; agentic?: boolean }): IconName =>
  KIND[lane.kind] ?? (lane.kind === 'work' && lane.agentic ? 'bot' : 'inbox');
