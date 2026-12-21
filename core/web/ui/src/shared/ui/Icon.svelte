<script lang="ts">
  // Our own 24px stroke icons, drawn for this page.
  const PATHS = {
    board: 'M4 5h4v14H4zM10 5h4v9h-4zM16 5h4v6h-4z',
    epics: 'M12 3l8 4-8 4-8-4zM4 12l8 4 8-4M4 16.5l8 4 8-4',
    roadmap: 'M4 6h9M4 12h14M4 18h7M16 6h4M20 18h0',
    logbook: 'M6 4h11a1 1 0 011 1v14a1 1 0 01-1 1H6zM6 4v16M10 9h5M10 13h5',
    settings: 'M4 7h9M17 7h3M4 17h3M11 17h9M15 5v4M9 15v4',
    notes: 'M5 4h14v12l-4 4H5zM15 20v-4h4M8 9h8M8 13h5',
    search: 'M11 4a7 7 0 100 14 7 7 0 000-14zM16.5 16.5L20 20',
    plus: 'M12 5v14M5 12h14',
    sidebar: 'M4 5h16v14H4zM9 5v14',
    close: 'M6 6l12 12M18 6L6 18',
    sun: 'M12 8a4 4 0 100 8 4 4 0 000-8zM12 3v2M12 19v2M3 12h2M19 12h2M5.6 5.6L7 7M17 17l1.4 1.4M5.6 18.4L7 17M17 7l1.4-1.4',
    moon: 'M20 14.5A8 8 0 019.5 4a8 8 0 1010.5 10.5z',
    dot: 'M12 9a3 3 0 100 6 3 3 0 000-6z',
    menu: 'M4 7h16M4 12h16M4 17h16',
    install: 'M12 4v11M7.5 10.5L12 15l4.5-4.5M5 19h14',
    wide: 'M3 12h7M6 9l-3 3 3 3M21 12h-7M18 9l3 3-3 3',
    narrow: 'M10 12H4M7 9l-3 3 3 3M14 12h6M17 9l3 3-3 3',
    bell: 'M6 16v-5a6 6 0 0112 0v5l1.5 2h-15zM10 20.5a2 2 0 004 0',
    work: 'M5 12h13M13 6.5l5.5 5.5-5.5 5.5',
    check: 'M5 12.5l4.5 4.5L19 7',
    pause: 'M8.5 5v14M15.5 5v14',
    warn: 'M12 4l9 16H3zM12 10v4.5M12 17.2h0',
    file: 'M6 4h8l4 4v12H6zM14 4v4h4M9 13h6M9 16h4',
    user: 'M12 4a4 4 0 100 8 4 4 0 000-8zM5 20a7 7 0 0114 0',
  } as const;
  export type IconName = keyof typeof PATHS;

  let { name, size = 18, label }: { name: IconName; size?: number; label?: string } = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="1.7"
  stroke-linecap="round"
  stroke-linejoin="round"
  role={label ? 'img' : undefined}
  aria-label={label}
  aria-hidden={label ? undefined : 'true'}
>
  <path d={PATHS[name]} />
</svg>
