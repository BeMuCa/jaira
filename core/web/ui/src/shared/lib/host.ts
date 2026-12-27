// Is this page opened where 'jaira web' runs? Through --allow-host it only
// reads: the server answers every write with 403.
export const isLocalHost = () => /^(localhost|127(\.\d+){3}|\[::1\])$/.test(location.hostname);
