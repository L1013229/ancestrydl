package commands

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/chrisrob11/ancestrydl/pkg/ancestry"
)

func TestSourcesUseOneSnapshotAndRetryMissingPages(t *testing.T) {
	page := &ancestry.ResearchData{
		PersonFacts: []ancestry.PersonFactDetail{{TypeString: Birth}},
		PersonSources: []ancestry.PersonSourceDetail{
			{Title: "no image"},
			{RecordImageUrl: "img", CitationId: "cid", DatabaseId: "db", RecordId: "rid", Title: "record"},
		},
	}
	for _, tc := range []struct {
		name                   string
		first                  *ancestry.ResearchData
		err                    error
		calls, records, events int
	}{
		{"success", page, nil, 1, 1, 1},
		{"signed image", &ancestry.ResearchData{PersonSources: []ancestry.PersonSourceDetail{
			{RecordImageUrl: "image?expired"},
		}}, nil, 2, 1, 0},
		{"empty", &ancestry.ResearchData{PersonSources: []ancestry.PersonSourceDetail{}}, nil, 1, 0, 0},
		{"missing sources", &ancestry.ResearchData{}, nil, 2, 1, 0},
		{"missing page", nil, nil, 2, 1, 0},
		{"failure", nil, errors.New("temporary error"), 2, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			persons := []ancestry.Person{{PID: "p"}}
			calls := 0
			read := func(tree, person string) (*ancestry.ResearchData, error) {
				if tree != "t" || person != persons[0].PID {
					t.Fatalf("unexpected lookup %s %s", tree, person)
				}
				calls++
				if calls == 1 {
					return tc.first, tc.err
				}
				return page, nil
			}
			rows := fetchFactsForAllPersons(read, "t", persons)
			got := rows[0].orRetry(read, "t", persons[0].PID)
			if calls != tc.calls || len(got) != tc.records || len(persons[0].Events) != tc.events {
				t.Fatalf("got %d reads, %d records, %d events", calls, len(got), len(persons[0].Events))
			}
			if len(got) > 0 && got[0] != page.PersonSources[1] {
				t.Fatalf("unexpected image source %+v", got)
			}
		})
	}
}

func TestSiblingInferencePreservesOrderAndPrecedence(t *testing.T) {
	persons := []ancestry.Person{
		{PID: "p", Events: []ancestry.Event{{Date: 1}, {Date: 2}, {Date: 3}}},
		{PID: "full", GivenName: "First", Events: []ancestry.Event{{Type: Birth, Date: 1}}},
		{PID: "half", GivenName: "Last", Events: []ancestry.Event{{Type: Birth, Date: 1}, {Type: Birth, Date: 2}}},
		{PID: "parent", GivenName: "Parent", Events: []ancestry.Event{{Type: Death, Date: 2}}},
		{Events: []ancestry.Event{{Type: Birth, Date: 3}}},
	}
	relationships := map[string]PersonRelationship{
		"p":    {Parents: []RelationshipReference{{PersonID: "parent"}, {PersonID: "other"}}},
		"full": {Parents: []RelationshipReference{{PersonID: "parent"}, {PersonID: "other"}}},
		"half": {Parents: []RelationshipReference{{PersonID: "parent"}, {PersonID: "parent"}}},
	}
	count := inferEventTypes(persons, relationships)
	got := persons[0].Events
	if count != 2 || got[0].Type != "Birth of sibling Last" || got[1].Type != "Death of parent Parent" || got[2].Type != "" {
		t.Fatalf("inferred %d events: %+v", count, got)
	}
}

func TestSaveTreeWithoutMetadata(t *testing.T) {
	dir := t.TempDir()
	media, records, err := saveTreeOutput(nil, "fallback", dir, nil, nil, nil, nil)
	if err != nil || media != 0 || records != 0 {
		t.Fatalf("saving empty tree: %d media, %d records, %v", media, records, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "metadata.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tree TreeExport
	if err := json.Unmarshal(data, &tree); err != nil {
		t.Fatal(err)
	}
	if tree.TreeName != tree.TreeID || tree.TreeID == "" || tree.TreeInfo != nil {
		t.Fatalf("unexpected fallback metadata: %+v", tree)
	}
}
