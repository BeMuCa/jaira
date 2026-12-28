<script module lang="ts">
  // 24px stroke icons, drawn for this page.
  const PATHS = {
    board: 'M4 4h3a1 1 0 011 1v14a1 1 0 01-1 1H4a1 1 0 01-1-1V5a1 1 0 011-1zM11 4h3a1 1 0 011 1v8a1 1 0 01-1 1h-3a1 1 0 01-1-1V5a1 1 0 011-1zM18 4h2a1 1 0 011 1v11a1 1 0 01-1 1h-2a1 1 0 01-1-1V5a1 1 0 011-1z',
    epics: 'M12 3l9 5-9 5-9-5zM3 13l9 5 9-5',
    roadmap: 'M2.5 6a2.5 2.5 0 105 0a2.5 2.5 0 10-5 0M16.5 18a2.5 2.5 0 105 0a2.5 2.5 0 10-5 0M7.5 6H15a3 3 0 010 6H9a3 3 0 000 6h7.5',
    logbook: 'M5 4h13v16H5zM9 4v16M12.5 8.5h2.5',
    settings: 'M4 7h9M17 7h3M4 17h3M11 17h9M13 7a2 2 0 104 0a2 2 0 10-4 0M7 17a2 2 0 104 0a2 2 0 10-4 0',
    notes: 'M6 3h8l4 4v14H6zM9 12h6M9 16h4',
    search: 'M4 11a7 7 0 1014 0a7 7 0 10-14 0M20 20l-4-4',
    plus: 'M12 5v14M5 12h14',
    sidebar: 'M5 4h14a2 2 0 012 2v12a2 2 0 01-2 2H5a2 2 0 01-2-2V6a2 2 0 012-2zM9 4v16',
    close: 'M18 6L6 18M6 6l12 12',
    sun: 'M8 12a4 4 0 108 0a4 4 0 10-8 0M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.4 1.4M17.6 17.6L19 19M5 19l1.4-1.4M17.6 6.4L19 5',
    moon: 'M20 14.5A8.5 8.5 0 019.5 4a8.5 8.5 0 1010.5 10.5z',
    system: 'M5 4h14a2 2 0 012 2v8a2 2 0 01-2 2H5a2 2 0 01-2-2V6a2 2 0 012-2zM8 20h8M12 16v4',
    menu: 'M4 7h16M4 12h16M4 17h16',
    install: 'M12 4v11M7.5 10.5L12 15l4.5-4.5M5 19h14',
    up: 'M6 15l6-6 6 6',
    down: 'M6 9l6 6 6-6',
    copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
    more: 'M5 12h.01M12 12h.01M19 12h.01',
    wide: 'M3 12h7M6 9l-3 3 3 3M21 12h-7M18 9l3 3-3 3',
    narrow: 'M10 12H4M7 9l-3 3 3 3M14 12h6M17 9l3 3-3 3',
    bell: 'M6 16v-5a6 6 0 0112 0v5l1.5 2h-15zM10 20.5a2 2 0 004 0',
    check: 'M5 12.5l4.5 4.5L19 7',
    pause: 'M8.5 5v14M15.5 5v14',
    warn: 'M12 4l9 16H3zM12 10v4.5M12 17.2h0',
    file: 'M6 4h8l4 4v12H6zM14 4v4h4M9 13h6M9 16h4',
    bot: 'M6 8h12a2 2 0 012 2v8a2 2 0 01-2 2H6a2 2 0 01-2-2v-8a2 2 0 012-2zM12 4v4M12 3.5h0M9 13h0M15 13h0M9 17h6',
    chat: 'M5 5h14a1 1 0 011 1v9a1 1 0 01-1 1h-8l-5 4v-4H5a1 1 0 01-1-1V6a1 1 0 011-1z',
    back: 'M15 6l-6 6 6 6',
    inbox: 'M4 13l3-8h10l3 8v6H4zM4 13h5l1.5 3h3L15 13h5',
    user: 'M12 4a4 4 0 100 8 4 4 0 000-8zM5 20a7 7 0 0114 0',
    filter: 'M4 5h16l-6 7.5V19l-4-2v-4.5z',
  } as const;
  export type IconName = keyof typeof PATHS;
</script>

<script lang="ts">
  let { name, size = 16, label }: { name: IconName; size?: number; label?: string } = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
  stroke-linecap="round"
  stroke-linejoin="round"
  role={label ? 'img' : undefined}
  aria-label={label}
  aria-hidden={label ? undefined : 'true'}
>
  <path d={PATHS[name]} />
</svg>
