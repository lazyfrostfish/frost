package appui

import (
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	"orbit/internal/orbit"
)

func TestSearchDropsQueuedResults(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "demo.txt"), []byte("old\nnew\nnew"), 0644); err != nil {
		t.Fatal(err)
	}
	svc := orbit.New()
	svc.SetUserDataDir(t.TempDir())
	if _, err := svc.OpenProject(root); err != nil {
		t.Fatal(err)
	}
	postMu.Lock()
	oldQueue, oldCtx := postQueue, appCtx
	postQueue, appCtx = nil, nil
	postMu.Unlock()
	defer func() { postMu.Lock(); postQueue, appCtx = oldQueue, oldCtx; postMu.Unlock() }()
	synctest.Test(t, func(t *testing.T) {
		search := newTextSearch()
		defer search.clear()
		for _, q := range []string{"old", "new"} {
			search.start(svc, q, orbit.SearchOptions{}, 1)
			synctest.Wait()
		}
		if len(postQueue) != 2 {
			t.Fatalf("queued %d callbacks", len(postQueue))
		}
		postQueue[1]()
		postQueue[0]()
		if hits := search.hits.Peek(); len(hits) != 1 || hits[0].Text != "new" {
			t.Fatalf("unexpected results: %+v", hits)
		}
		search.clear()
		postQueue[1]()
		if len(search.hits.Peek()) != 0 {
			t.Fatal("queued callback restored cleared results")
		}
	})
}
