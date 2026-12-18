package core

import (
	"testing"

	"github.com/zk-org/zk/internal/util/test/assert"
)

func TestTagFilterMatches(t *testing.T) {
	test := func(query string, tags []string, expected bool) {
		t.Helper()
		filters, err := ParseTagFilters([]string{query})
		assert.Nil(t, err)
		assert.Equal(t, len(filters), 1)
		assert.Equal(t, filters[0].Matches(tags), expected)
	}

	test("work", []string{"home", "work"}, true)
	test("work", []string{"workshop"}, false)
	test("work", []string{"Work"}, false)
	test("work", []string{}, false)
	test("home OR work", []string{"work"}, true)
	test("home|work", []string{"work"}, true)
	test("home OR work", []string{"garden"}, false)
	test("NOT work", []string{"work"}, false)
	test("-work", []string{"home"}, true)
	test("NOT work", []string{}, true)
	test("year/*", []string{"year/2026/12"}, true)
	test("w*", []string{"work/urgent"}, true)
	test("year/201?", []string{"year/2019"}, true)
	test("year/201[^9]", []string{"year/2019"}, false)
}

func TestParseTagFiltersSkipsBlankQueries(t *testing.T) {
	filters, err := ParseTagFilters([]string{"", " ", "work"})
	assert.Nil(t, err)
	assert.Equal(t, filters, []TagFilter{{Globs: []string{"work"}}})
}

func TestParseTagFiltersRejectsNegationInOrGroup(t *testing.T) {
	_, err := ParseTagFilters([]string{"home OR NOT work"})
	assert.Err(t, err, "cannot negate a tag in a OR group: home OR NOT work")
}
