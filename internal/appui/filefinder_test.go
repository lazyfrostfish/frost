package appui

import (
	"testing"

	"orbit/internal/orbit"

	"github.com/egoist/mygo/ui/command"
)

func TestFileFinderEntriesFlattensFiles(t *testing.T) {
	tree := []orbit.TreeEntry{
		{Name: "src", Dir: true, Children: []orbit.TreeEntry{
			{Name: "main.go", Rel: "src/main.go", Path: "/p/src/main.go"},
		}},
		{Name: "README.md", Rel: "README.md", Path: "/p/README.md"},
	}
	files := fileFinderEntries(tree)
	if len(files) != 2 || files[0].rel != "src/main.go" || files[1].rel != "README.md" {
		t.Fatalf("entries = %+v", files)
	}
}

func TestFileFinderScorePrefersBasename(t *testing.T) {
	items := []command.Item{
		{ID: "deep", Title: "vendor/maintainer/notes.md", Detail: "/p/vendor/maintainer/notes.md"},
		{ID: "src", Title: "src/main.go", Detail: "/p/src/main.go"},
	}
	terms := palTerms("main")
	src, ok := fileFinderScore(items[1], terms)
	if !ok {
		t.Fatal("src/main.go should match")
	}
	deep, ok := fileFinderScore(items[0], terms)
	if !ok {
		t.Fatal("deep path should match")
	}
	if src <= deep {
		t.Fatalf("basename match score %d should beat deep path score %d", src, deep)
	}
}

func TestFileFinderScoreRequiresAllTerms(t *testing.T) {
	item := command.Item{ID: "a", Title: "src/main.go", Detail: "/p/src/main.go"}
	if _, ok := fileFinderScore(item, palTerms("src main")); !ok {
		t.Fatal("src main should match")
	}
	if _, ok := fileFinderScore(item, palTerms("src missing")); ok {
		t.Fatal("missing term should not match")
	}
}

func TestKeymapPresetsIncludeModalEditors(t *testing.T) {
	for _, id := range []string{"neovim", "helix", "vim", "vscode", "idea", "default"} {
		if !validBuiltInKeymap(id) {
			t.Fatalf("%q should be a built-in keymap", id)
		}
	}
	if !isModalKeymap("neovim") || !isModalKeymap("helix") || !isModalKeymap("vim") {
		t.Fatal("vim, neovim and helix should be modal keymaps")
	}
	if isModalKeymap("vscode") {
		t.Fatal("vscode should not be modal")
	}
}
