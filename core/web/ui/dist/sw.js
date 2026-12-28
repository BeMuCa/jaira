// Empty on purpose: the browser offers to install the board as an app when a
// service worker is registered, and this one has nothing else to do. A fetch
// handler would sit in front of /api/events (the live stream) and every write,
// and the board has nothing to show offline anyway. Do not add one.
