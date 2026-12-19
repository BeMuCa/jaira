// Header state that lives in the shell only. What the filter text and the
// needs-me toggle do to the board is the filter ticket's (YWGZM3). notice is a
// line the board page shows once, as when an address named a board that does
// not exist.
export const shell = $state({ filter: '', needsMe: false, notice: '' });
