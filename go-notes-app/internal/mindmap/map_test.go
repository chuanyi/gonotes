package mindmap

import "testing"

func TestStructureEditsPreserveSource(t *testing.T) {
	const source = "\ufeff# 计划\n\n- **内容**  \n  - 细节\n- 交付"
	m, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if m.At(m.Nodes[2].TextStart+3) != 2 || m.Nodes[2].Parent != 1 || m.Nodes[1].Depth != 1 {
		t.Fatal("invalid source mapping")
	}
	if got := m.Rename(1, "讨论"); got != "\ufeff# 计划\n\n- 讨论  \n  - 细节\n- 交付" {
		t.Fatalf("rename changed surrounding bytes: %q", got)
	}
	if _, _, ok := m.Move(1, 2, -1); ok {
		t.Fatal("moved a branch into its own descendant")
	}
	moved, at, ok := m.Move(1, 3, -1)
	if !ok || moved != "\ufeff# 计划\n\n- 交付\n  - **内容**  \n    - 细节" {
		t.Fatalf("move: %q", moved)
	}
	n, err := Parse(moved)
	if err != nil || n.Nodes[n.At(at)].Title != "**内容**" {
		t.Fatalf("moved node offset %d: %v", at, err)
	}
	added, at := n.Add(0, 1, "[链接](note.md)")
	if added[at:] != "- [链接](note.md)\n- 交付\n  - **内容**  \n    - 细节" {
		t.Fatalf("insert: %q at %d", added, at)
	}
	pruned, _ := n.Delete(1)
	if pruned != "\ufeff# 计划\n" {
		t.Fatalf("delete subtree: %q", pruned)
	}
}

func TestBadSource(t *testing.T) {
	for _, s := range []string{"", "## no root", "# root\n  - jump", "# root\n- ", "# root\n> quote", "# root\n- A\n   - B"} {
		if _, err := Parse(s); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}

func TestFoldAndLayoutMetadataRoundTrip(t *testing.T) {
	const legacy = "# 中心\r\n\r\n- A<br>B\r\n  - 子节点\r\n- Other"
	m, err := Parse(legacy)
	if err != nil || m.Layout != Tree {
		t.Fatalf("legacy map: %v", err)
	}
	folded := m.SetFolded(1, true)
	if folded != "# 中心\r\n\r\n+ A<br>B\r\n  - 子节点\r\n- Other" {
		t.Fatalf("fold changed source beyond the marker: %q", folded)
	}
	m, err = Parse(folded)
	if err != nil || !m.Nodes[1].Collapsed || m.Nodes[2].Parent != 1 {
		t.Fatalf("restoring the collapsed branch: %v", err)
	}
	m, err = Parse(m.SetLayout(Bilateral))
	if err != nil || m.Layout != Bilateral || !m.Nodes[1].Collapsed {
		t.Fatalf("restoring the layout and branch: %v", err)
	}
	m, err = Parse(m.SetFolded(0, true))
	if err != nil || !m.Nodes[0].Collapsed || m.Layout != Bilateral {
		t.Fatalf("restoring both metadata options: %v", err)
	}
	m, err = Parse(m.SetFolded(0, false))
	if err != nil || m.Nodes[0].Collapsed {
		t.Fatalf("expand root: %v", err)
	}
	m, err = Parse(m.SetLayout(Tree))
	if err != nil || m.SetFolded(1, false) != legacy {
		t.Fatalf("default markers and attributes were not removed: %v", err)
	}
}
