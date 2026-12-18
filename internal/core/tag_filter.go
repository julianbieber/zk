package core

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// TagFilter is a single criterion on a set of tags. It is satisfied when any
// tag matches any of the globs or, when negated, when none does.
type TagFilter struct {
	// Globs are case-sensitive patterns in which * also matches a /.
	Globs  []string
	Negate bool
}

var tagSeparatorRegex = regexp.MustCompile(`(\ OR\ )|\|`)

// ParseTagFilters parses tag queries such as "inbox OR todo" or "NOT done".
// Blank queries are skipped. It fails when a tag is negated in an OR group.
func ParseTagFilters(queries []string) ([]TagFilter, error) {
	filters := []TagFilter{}

	for _, query := range queries {
		filter := TagFilter{}
		for _, tag := range tagSeparatorRegex.Split(query, -1) {
			tag = strings.TrimSpace(tag)

			if strings.HasPrefix(tag, "-") {
				filter.Negate = true
				tag = strings.TrimPrefix(tag, "-")
			} else if strings.HasPrefix(tag, "NOT") {
				filter.Negate = true
				tag = strings.TrimPrefix(tag, "NOT")
			}

			tag = strings.TrimSpace(tag)
			if len(tag) == 0 {
				continue
			}
			filter.Globs = append(filter.Globs, tag)
		}

		if len(filter.Globs) == 0 {
			continue
		}
		if filter.Negate && len(filter.Globs) > 1 {
			return nil, fmt.Errorf("cannot negate a tag in a OR group: %s", query)
		}
		filters = append(filters, filter)
	}

	return filters, nil
}

func (f TagFilter) Matches(tags []string) bool {
	for _, glob := range f.Globs {
		for _, tag := range tags {
			if matchTagGlob(glob, tag) {
				return !f.Negate
			}
		}
	}
	return f.Negate
}

func matchTagGlob(glob string, tag string) bool {
	glob = strings.NewReplacer(`\`, `\\`, "/", "\x00").Replace(glob)
	tag = strings.ReplaceAll(tag, "/", "\x00")
	matched, err := path.Match(glob, tag)
	return err == nil && matched
}
