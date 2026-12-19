package diff_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/r3labs/diff/v3"
)

type displayKey string

func (k displayKey) String() string { return strings.ToUpper(string(k)) }

func TestPatchNamedStringKeyWithStringer(t *testing.T) {
	type values map[displayKey]string
	for _, tc := range []struct {
		name     string
		from, to values
	}{
		{"create", values{"ITEM": "keep"}, values{"ITEM": "keep", "item": "new"}},
		{"update", values{"ITEM": "keep", "item": "old"}, values{"ITEM": "keep", "item": "new"}},
		{"delete", values{"ITEM": "keep", "item": "old"}, values{"ITEM": "keep"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := diff.NewDiffer()
			if err != nil {
				t.Fatal(err)
			}
			changes, err := d.Diff(tc.from, tc.to)
			if err != nil {
				t.Fatal(err)
			}
			if len(changes) != 1 || !reflect.DeepEqual(changes[0].Path, []string{"item"}) {
				t.Errorf("want raw key item, got %#v", changes)
			}
			log := d.Patch(changes, &tc.from)
			if log.ErrorCount() != 0 || !reflect.DeepEqual(tc.from, tc.to) {
				t.Errorf("patch errors=%d, got %#v, want %#v", log.ErrorCount(), tc.from, tc.to)
			}
		})
	}
}

func TestDiffMissingMapWithStringerKey(t *testing.T) {
	type groups map[string]map[displayKey]string
	with := groups{"group": {"item": "value"}}
	for _, tc := range []struct{ from, to groups }{{groups{}, with}, {with, groups{}}} {
		changes, err := diff.Diff(tc.from, tc.to)
		if err != nil {
			t.Fatal(err)
		}
		if len(changes) != 1 || !reflect.DeepEqual(changes[0].Path, []string{"group", "item"}) {
			t.Errorf("want group.item, got %#v", changes)
		}
	}
}
