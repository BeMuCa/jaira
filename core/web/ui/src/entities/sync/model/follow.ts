import type { SyncState } from './types';

// 'jaira web' sends an event every 10 s at the latest (eventBeat in events.go).
// A connection silent for longer is dead, though the browser may not know: the
// computer slept, or a phone changed its network.
export const SILENCE_MS = 25_000;
export const RETRY_MS = 3_000;
// Everything is read again this often without a change: the net under the
// events, for a file system that tells of no change.
export const REREAD_MS = 60_000;
// A read that takes longer holds up the next one no more: the answer may never
// come, after a sleep or on another network.
export const HELD_MS = 10_000;

export interface Heard {
  sync: (state: SyncState) => void;
  // Something changed, or may have while nobody listened: read it all again.
  changed: () => void;
  // 'jaira web' cannot be reached; tried again until sync says it can.
  lost: () => void;
}

export interface Stream {
  addEventListener: (name: string, hear: (e: { data?: string }) => void) => void;
  close: () => void;
}

// What follow needs of the browser; the tests put their own in its place.
export interface World {
  open: (url: string) => Stream;
  isVisible: () => boolean;
  onVisibility: (hear: () => void) => () => void;
  after: (ms: number, act: () => void) => () => void;
  now: () => number;
}

const browser: World = {
  open: (url) => new EventSource(url),
  isVisible: () => document.visibilityState === 'visible',
  onVisibility: (hear) => {
    document.addEventListener('visibilitychange', hear);
    return () => document.removeEventListener('visibilitychange', hear);
  },
  after: (ms, act) => {
    const t = setTimeout(act, ms);
    return () => clearTimeout(t);
  },
  now: () => Date.now(),
};

// Listens to url for as long as the page is on screen, and returns what ends it.
// A page in the background holds no connection: it costs nothing there, and a
// browser allows only six to one address, over all tabs.
export function follow(url: string, heard: Heard, world: World = browser): () => void {
  let stream: Stream | undefined;
  let stopTimer = () => {};

  function hangUp() {
    stopTimer();
    stream?.close();
    stream = undefined;
  }

  // The browser's own reconnect gives up on an error status, which is what a
  // proxy answers while the command is down: so it is done here for every case.
  function lost() {
    hangUp();
    heard.lost();
    stopTimer = world.after(RETRY_MS, connect);
  }

  function connect() {
    hangUp();
    const mine = world.open(url);
    stream = mine;
    // When everything was last told to be read, on this connection.
    let toldAt = -Infinity;
    const tell = () => {
      toldAt = world.now();
      heard.changed();
    };
    const alive = () => {
      stopTimer();
      stopTimer = world.after(SILENCE_MS, lost);
    };
    alive();
    mine.addEventListener('sync', (e) => {
      if (stream !== mine) return;
      alive();
      heard.sync(JSON.parse(e.data ?? '{}') as SyncState);
      if (world.now() - toldAt >= REREAD_MS) tell();
    });
    mine.addEventListener('change', () => {
      if (stream !== mine) return;
      alive();
      tell();
    });
    mine.addEventListener('error', () => { if (stream === mine) lost(); });
  }

  const look = () => (world.isVisible() ? connect() : hangUp());
  const stopLooking = world.onVisibility(look);
  look();
  return () => {
    stopLooking();
    hangUp();
  };
}

// Runs read one at a time: asked for meanwhile, it runs once more afterwards.
// Reads that overtook each other would all be thrown away while an agent writes.
// One that takes longer than HELD_MS is overtaken all the same, so read has to
// drop an answer that comes after a newer one.
export function oneAtATime(read: () => Promise<void>, after = browser.after): () => Promise<void> {
  let isReading = false;
  let isAsked = false;
  return async () => {
    isAsked = true;
    if (isReading) return;
    isReading = true;
    try {
      while (isAsked) {
        isAsked = false;
        await new Promise<void>((done) => {
          const stop = after(HELD_MS, done);
          void read().catch(() => {}).then(() => { stop(); done(); });
        });
      }
    } finally {
      isReading = false;
    }
  };
}
