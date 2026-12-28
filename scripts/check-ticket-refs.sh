#!/usr/bin/env bash
# Refuses a ticket file that was never a state of its ticket's ref.
#
# A ticket is written on its ref (refs/jaira/tickets/<id>) and nowhere else; the
# file in a commit is a copy jaira makes of it ('jaira export', which the
# pre-commit hook runs). A file somebody edited says something the board does not.
#
# Asked is whether the ref ever had the file, not whether it has it now: notes and
# lane changes go on after the commit, so an older state is the normal case. A
# ticket without a ref passes: 'jaira snapshot' deletes the refs of tickets that
# have landed, and a ticket made where no remote was in reach has none.
#
# It looks at every ticket file under .jaira/ (tickets, logbook, archive) that head
# has different from the point it left base at, as head has it. It only reads: the
# refs come from <remote>, which is the repository the pull request goes to, so it
# is the same for one from a fork.
#
# Usage: check-ticket-refs.sh <base> [<head>] [<remote>]   (HEAD, origin)
set -euo pipefail

base=${1:?usage: $0 <base> [<head>] [<remote>]}
head=${2:-HEAD}
remote=${3:-origin}

from=$(git merge-base "$base" "$head")

# mode, blob and path of every changed ticket file, NUL-separated: a title can
# leave any character in a file name.
ids=() blobs=() paths=()
while IFS= read -r -d '' meta && IFS= read -r -d '' path; do
	read -r _ mode _ blob _ <<<"$meta"
	name=${path##*/}
	id=$(printf '%s' "${name:0:26}" | tr '[:lower:]' '[:upper:]')
	[[ $id =~ ^[0-9A-HJKMNP-TV-Z]{26}$ && ${name:26:1} == [-.] ]] || continue
	[[ $mode == 100* ]] || {
		echo "::error::$path is not a plain file"
		exit 1
	}
	ids+=("$id") blobs+=("$blob") paths+=("$path")
done < <(git diff-tree -r -z --no-renames --diff-filter=d "$from" "$head" -- \
	':(top,glob)**/.jaira/tickets/*.md' ':(top,glob)**/.jaira/archive/*.md' ':(top,glob)**/.jaira/logbook/*/*.md')

[ ${#ids[@]} -gt 0 ] || exit 0

# Listed first: git fetch fails for a ref that is not there, and that must not
# look like a remote that did not answer.
there=$(git ls-remote "$remote" 'refs/jaira/tickets/*')
specs=()
for id in $(printf '%s\n' "${ids[@]}" | sort -u); do
	if grep -q "refs/jaira/tickets/$id\$" <<<"$there"; then
		specs+=("+refs/jaira/tickets/$id:refs/jaira-check/$id")
	fi
done
[ ${#specs[@]} -eq 0 ] || git fetch --quiet --no-tags "$remote" "${specs[@]}"

# Whether the ref had the file but for its line endings, which core.autocrlf and
# editors change and jaira does not count either.
had_text() {
	local want
	want=$(git cat-file blob "$1" | tr -d '\r' | git hash-object --stdin)
	while read -r type sha; do
		[ "$type" = blob ] || continue
		[ "$(git cat-file blob "$sha" | tr -d '\r' | git hash-object --stdin)" != "$want" ] || return 0
	done < <(git cat-file --batch-check='%(objecttype) %(objectname)' <<<"$2")
	return 1
}

bad=0
for i in "${!ids[@]}"; do
	ref=refs/jaira-check/${ids[$i]}
	grep -q "refs/jaira/tickets/${ids[$i]}\$" <<<"$there" || continue
	had=$(git rev-list --objects "$ref" | cut -d' ' -f1)
	grep -qx "${blobs[$i]}" <<<"$had" && continue
	had_text "${blobs[$i]}" "$had" && continue
	echo "::error::${paths[$i]} was never a state of its ref refs/jaira/tickets/${ids[$i]}"
	bad=1
done

if [ "$bad" = 1 ]; then
	echo
	echo "Nobody edits a ticket file: 'jaira set', 'note' and 'dod' write the ticket, and the"
	echo "file is a copy. Run 'jaira export <id>' on this branch and commit the file it stages"
	echo "together with code; for one in the logbook or the archive, take the edit back."
	echo "Committed without a network? Any jaira command in that clone sends the ticket; run this again."
	exit 1
fi
