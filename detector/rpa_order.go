package detector

import "sort"

// orderRPAArchives applies the same descending filename priority used by
// Ren'Py's archive loader. When several archives contain the same member,
// the first archive extracted must be the one that wins at runtime.
func orderRPAArchives(paths []string) {
	sort.Sort(sort.Reverse(sort.StringSlice(paths)))
}
