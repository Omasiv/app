package sitecopy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func TestReferenceGoldens(t *testing.T) {
	cases := []struct {
		name         string
		body         string
		replacements map[string]string
		want         string
	}{
		{
			"inline image and attachment",
			"![cover](../assets/cover%20photo.png) and [file](./paper.pdf)\n",
			map[string]string{
				"../assets/cover%20photo.png": "/media/cover.png",
				"./paper.pdf":                 "/media/paper.pdf",
			},
			"![cover](/media/cover.png) and [file](/media/paper.pdf)\n",
		},
		{
			"reference image shared",
			"![a][shared]\n![b][shared]\n\n[shared]: ../img/a.png\n",
			map[string]string{"../img/a.png": "/img/a.png"},
			"![a][shared]\n![b][shared]\n\n[shared]: /img/a.png\n",
		},
		{
			"query and fragment",
			"![photo](images/a.png?size=large#crop)\n",
			map[string]string{"images/a.png?size=large#crop": "/new/a.png"},
			"![photo](/new/a.png?size=large#crop)\n",
		},
		{
			"bundle relative",
			"[peer](./peer.md) ![asset](./image.png)\n",
			map[string]string{
				"./peer.md":   "https://source.test/peer/",
				"./image.png": "/media/image.png",
			},
			"[peer](https://source.test/peer/) ![asset](/media/image.png)\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inventory := InventoryReferences([]byte(tc.body), nil, nil)
			byRef := map[string]string{}
			for _, asset := range inventory.Assets {
				if replacement, ok := tc.replacements[asset.Reference]; ok {
					byRef[asset.ID] = replacement
				}
			}
			got, _, err := Rewrite([]byte(tc.body), nil, inventory, byRef)
			if err != nil {
				t.Fatalf("Rewrite(%q): %v", tc.body, err)
			}
			if string(got) != tc.want {
				t.Errorf("Rewrite(%q) = %q, want %q", tc.body, got, tc.want)
			}
		})
	}
}

func TestReferenceInventoryClassifiesAndPreservesUnrelatedBytes(t *testing.T) {
	body := []byte(
		"before `![ignored](x.png)`\n\n![image](images/a%20b.jpg)\n[download](files/book.pdf)\n[entry](../other.md)\n[external](https://example.test/a.png)\n",
	)
	inventory := InventoryReferences(body, nil, nil)
	kinds := map[string]bool{}
	for _, asset := range inventory.Assets {
		kinds[asset.Kind] = true
	}
	for _, kind := range []string{"image", "attachment", "contentLink", "external"} {
		if !kinds[kind] {
			t.Errorf("InventoryReferences kinds = %v, missing %s", kinds, kind)
		}
	}
	assets := map[string]string{}
	for _, asset := range inventory.Assets {
		if asset.Kind == "image" {
			assets[asset.ID] = "/rewritten.jpg"
		}
	}
	got, _, err := Rewrite(body, nil, inventory, assets)
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	if strings.Contains(string(got), "ignored") == false ||
		!strings.Contains(string(got), "[download](files/book.pdf)") {
		t.Errorf("Rewrite changed unrelated bytes: %q", got)
	}
}

func TestReferenceFieldPathsRewrite(t *testing.T) {
	fieldsSchema := []schema.Field{
		{
			Name: "seo",
			Type: schema.Object,
			Fields: []schema.Field{
				{Name: "image", Type: schema.Image},
				{Name: "gallery", Type: schema.List, Of: schema.Image},
			},
		},
	}
	fields := map[string]any{
		"seo": map[string]any{
			"image":   "media/hero.png?x=1",
			"gallery": []any{"media/a.png", "media/b.png"},
		},
	}
	inventory := InventoryReferences(nil, fields, fieldsSchema)
	replacements := map[string]string{}
	for _, asset := range inventory.Assets {
		replacements[asset.ID] = "/copy/" + filepath.Base(strings.Split(asset.Reference, "?")[0])
	}
	_, got, err := Rewrite(nil, fields, inventory, replacements)
	if err != nil {
		t.Fatalf("Rewrite fields: %v", err)
	}
	seo := got["seo"].(map[string]any)
	if seo["image"] != "/copy/hero.png?x=1" {
		t.Errorf("Rewrite image field = %#v, want query preserved", seo["image"])
	}
	gallery := seo["gallery"].([]any)
	if gallery[0] != "/copy/a.png" || gallery[1] != "/copy/b.png" {
		t.Errorf("Rewrite gallery = %#v, want paths rewritten", gallery)
	}
}

func TestMarkdownFieldRewriteGolden(t *testing.T) {
	input, err := os.ReadFile("testdata/references/markdown-fields.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/references/markdown-fields.want.json")
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]any{}
	if err := json.Unmarshal(input, &fields); err != nil {
		t.Fatal(err)
	}
	fieldsSchema := []schema.Field{{
		Name: "seo", Type: schema.Object, Fields: []schema.Field{
			{Name: "summary", Type: schema.Markdown},
			{Name: "cards", Type: schema.List, Of: schema.Markdown},
		},
	}}
	inventory := InventoryReferences(nil, fields, fieldsSchema)
	replacements := map[string]string{}
	for _, asset := range inventory.Assets {
		if asset.Kind != "image" {
			continue
		}
		base, _ := splitSuffix(asset.Reference)
		replacements[asset.ID] = "/copied/" + filepath.Base(base)
	}
	_, got, err := Rewrite(nil, fields, inventory, replacements)
	if err != nil {
		t.Fatalf("Rewrite Markdown fields: %v", err)
	}
	encoded, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	encoded = append(encoded, '\n')
	if string(encoded) != string(want) {
		t.Errorf("Rewrite Markdown fields = %s, want %s", encoded, want)
	}
}

func TestUnsupportedGeneratorReferenceWarning(t *testing.T) {
	inventory := InventoryReferences([]byte("{{< figure src=\"photo.png\" >}}\n"), nil, nil)
	if len(inventory.Diagnostics) != 1 || inventory.Diagnostics[0].Severity != "warning" {
		t.Errorf("InventoryReferences diagnostics = %+v, want warning", inventory.Diagnostics)
	}
}

func TestReferenceGoldenFiles(t *testing.T) {
	entries, err := os.ReadDir("testdata/references")
	if err != nil {
		t.Fatalf("ReadDir references: %v", err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".md" || strings.HasSuffix(entry.Name(), ".want.md") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".md")
		input, err := os.ReadFile(filepath.Join("testdata/references", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(filepath.Join("testdata/references", name+".want.md"))
		if err != nil {
			t.Fatal(err)
		}
		inventory := InventoryReferences(input, nil, nil)
		replacements := map[string]string{}
		for _, asset := range inventory.Assets {
			if asset.Kind == "image" {
				replacements[asset.ID] = "/copied/asset.png"
			}
		}
		got, _, err := Rewrite(input, nil, inventory, replacements)
		if err != nil {
			t.Fatalf("Rewrite %s: %v", name, err)
		}
		if string(got) != string(want) {
			t.Errorf("Rewrite(%s) = %q, want %q", name, got, want)
		}
	}
}
