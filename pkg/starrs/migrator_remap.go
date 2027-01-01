package starrs

import (
	"slices"
	"strings"
	"unicode"
)

// updateInvalidMediaFiles remaps leftover track or book files onto a root folder.
// These rows keep their album and file names. Artist or author folders are
// rewritten only when the old folder uniquely matches a current library folder.
func (s *Starrs) updateInvalidMediaFiles(
	sql *sqlConn,
	column *TableColumn,
	newPath string,
	ids map[int64]bool,
) (string, error) {
	current, err := sql.GetEntries(s.ctx, column)
	if err != nil {
		return "", err
	}

	parents, err := s.parentFolders(sql, column.Table)
	if err != nil {
		return "", err
	}

	selected := make([]*Entry, 0, len(current))
	for _, entry := range current {
		if ids[int64(entry.ID)] {
			selected = append(selected, entry)
		}
	}

	folders := artistFolderMap(parents)
	rootByID := mediaRootByID(current, folders)
	counter := 0
	rows := int64(0)

	for _, entry := range selected {
		counter++
		s.emit("DBfileCount", map[string]int{column.Table: counter})

		updatePath, ok := remapMediaFilePath(entry.Path, rootByID[entry.ID], newPath, folders)
		if !ok {
			s.log.Debugf("Skipping media path (no remap): %s", entry.Path)
			continue
		}

		res, err := sql.UpdateByID(column.Table, column.Column, updatePath, entry.ID)
		if err != nil {
			return "", err
		}

		r, _ := res.RowsAffected()
		rows += r
	}

	return s.log.Translate("Updated %d rows in table %s.", rows, column.Table), nil
}

func (s *Starrs) parentFolders(sql *sqlConn, table string) ([]string, error) {
	switch table {
	case "TrackFiles":
		return sql.RowsStringSlice(s.ctx, "SELECT Path FROM Artists")
	case "BookFiles":
		return sql.RowsStringSlice(s.ctx, "SELECT Path FROM Authors")
	default:
		return nil, nil
	}
}

func mediaRootByID(entries []*Entry, folders map[string]string) map[uint64]string {
	roots := mediaEntryRoots(entries, folders)
	rootByID := make(map[uint64]string, len(entries))
	for idx, entry := range entries {
		rootByID[entry.ID] = roots[idx]
	}

	return rootByID
}

// mediaEntryRoots returns the old library root for each file.
// Roots come from a matched artist or author folder. Files with no match reuse
// a sibling root when they already sit under it. Unmatched files with no such
// sibling are left blank so the remap skips them instead of guessing.
func mediaEntryRoots(entries []*Entry, folders map[string]string) []string {
	roots := make([]string, len(entries))
	known := make([]string, 0, len(entries))

	for idx, entry := range entries {
		roots[idx] = artistParentRoot(entry.Path, folders)
		if roots[idx] != "" && !slices.Contains(known, roots[idx]) {
			known = append(known, roots[idx])
		}
	}

	for idx, entry := range entries {
		if roots[idx] == "" {
			roots[idx] = longestContainingRoot(entry.Path, known)
		}
	}

	return roots
}

func mediaOldRoot(entries []*Entry, folders map[string]string) string {
	counts := map[string]int{}
	for _, root := range mediaEntryRoots(entries, folders) {
		if root != "" {
			counts[root]++
		}
	}

	best := ""
	bestCount := 0
	for root, count := range counts {
		if count > bestCount {
			best = root
			bestCount = count
		}
	}

	return best
}

func longestContainingRoot(path string, roots []string) string {
	best := ""
	for _, root := range roots {
		if pathInRoot(path, root) && len(rootPrefix(root)) > len(rootPrefix(best)) {
			best = root
		}
	}

	return best
}

func artistParentRoot(path string, folders map[string]string) string {
	parts := strings.Split(strings.Trim(slashNorm(path), "/"), "/")
	idx := artistFolderIndex(parts, folders)
	if idx <= 0 {
		return ""
	}

	root := strings.Join(parts[:idx], "/")
	switch {
	case strings.HasPrefix(slashNorm(path), "//"):
		return "//" + root
	case strings.HasPrefix(slashNorm(path), "/"):
		return "/" + root
	default:
		return root
	}
}

// artistFolderIndex finds the artist or author folder from the file side.
// Lidarr and Readarr normally store Artist/Album/file, or Author/Book/file.
// A Disc folder between the album and file is accepted. Share and root names
// are ignored, and an album folder is never treated as the artist.
func artistFolderIndex(parts []string, folders map[string]string) int {
	offset := 3
	if len(parts) >= 4 && discFolder(parts[len(parts)-2]) {
		offset = 4
	}

	idx := len(parts) - offset
	if idx <= 0 {
		return -1
	}

	if _, ok := folders[normalizeFolder(parts[idx])]; ok {
		return idx
	}

	return -1
}

func discFolder(name string) bool {
	norm := strings.Join(strings.Fields(strings.NewReplacer("_", " ", "-", " ").Replace(normalizeFolder(name))), " ")
	for _, prefix := range []string{"disc", "disk", "dvd", "cd"} {
		rest, ok := strings.CutPrefix(norm, prefix)
		if !ok {
			continue
		}

		rest = strings.TrimSpace(rest)
		if rest == "" {
			return true
		}

		for _, char := range rest {
			if char < '0' || char > '9' {
				return false
			}
		}

		return true
	}

	return false
}

func remapMediaFilePath(path, oldRoot, newRoot string, folders map[string]string) (string, bool) {
	if oldRoot == "" || newRoot == "" {
		return "", false
	}

	rest := pathRemainder(path, oldRoot)
	if rest == "" {
		return "", false
	}

	parts := strings.Split(rest, "/")
	if mapped, ok := folders[normalizeFolder(parts[0])]; ok {
		parts[0] = mapped
	}

	slash := pickSlash(newRoot)
	joined := strings.Join(parts, slash)
	root := strings.TrimRight(convertSlashes(newRoot, slash), slash)
	if root == "" {
		return slash + joined, true
	}

	return root + slash + joined, true
}

func pathRemainder(path, root string) string {
	pathN := slashNorm(path)
	rootN := rootPrefix(root)
	if rootN == "" || !pathInRoot(pathN, rootN) || slashNorm(pathN) == rootN {
		return ""
	}

	rest := strings.TrimPrefix(slashNorm(pathN), rootN)
	return strings.TrimPrefix(rest, "/")
}

func artistFolderMap(parents []string) map[string]string {
	leaves := make([]string, 0, len(parents))
	for _, parent := range parents {
		leaf := folderLeaf(parent)
		if leaf != "" {
			leaves = append(leaves, leaf)
		}
	}

	candidates := map[string][]string{}
	for _, leaf := range leaves {
		for _, key := range folderKeys(leaf) {
			candidates[key] = appendUnique(candidates[key], leaf)
		}
	}

	out := map[string]string{}
	for key, matches := range candidates {
		if len(matches) == 1 {
			out[key] = matches[0]
		}
	}

	return out
}

func folderKeys(leaf string) []string {
	norm := normalizeFolder(leaf)
	keys := []string{norm}

	if trimmed := strings.TrimRight(norm, "."); trimmed != "" && trimmed != norm {
		keys = append(keys, trimmed)
	}

	if name, _, ok := strings.Cut(norm, " -"); ok && name != "" {
		keys = append(keys, name, strings.TrimRight(name, "."))
	}

	if trimmed, ok := strings.CutPrefix(norm, "the "); ok {
		keys = append(keys, trimmed)
	}

	return keys
}

func folderLeaf(path string) string {
	path = strings.TrimRight(slashNorm(path), "/")
	idx := strings.LastIndex(path, "/")
	if idx < 0 {
		return path
	}

	return path[idx+1:]
}

func normalizeFolder(name string) string {
	var builder strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch r {
		case '\u2010', '\u2011', '\u2012', '\u2013', '\u2014', '\u2212':
			builder.WriteByte('-')
		default:
			builder.WriteRune(unicode.ToLower(r))
		}
	}

	return builder.String()
}

func appendUnique(values []string, value string) []string {
	if slices.Contains(values, value) {
		return values
	}

	return append(values, value)
}
