#!/bin/bash
# Checks an engine with every kind of run, one after the other: the run for a
# night, or for the end of a piece of work.
#
#   scripts/night.sh [minutes for each kind, 4 if not given] [further flags for check run]
#   ENGINES=yours scripts/night.sh      # another engine than the one in engine/
#
# Each night takes other random cases, as the date is the seed. Every kind runs,
# whatever the others find. What they find is added to internal/check/failures.txt,
# which the next run tries first. Commit that with the mend.
cd "$(dirname "$0")/.." || exit
minutes=${1:-4}
shift
seed=$(date +%Y%m%d)
go build -o bin/check ./cmd/check || exit
failed=0
run() {
	echo
	echo "## check run $*"
	bin/check run -engines "${ENGINES:-regolar}" -seed "$seed" "$@" || failed=1
}
run -for "${minutes}m" "$@"
for kind in -long -states -large -jumps; do
	run "$kind" -for "${minutes}m" "$@"
done
for list in -small -hard -real; do # each once from end to end
	run "$list" "$@"
done
exit $failed
