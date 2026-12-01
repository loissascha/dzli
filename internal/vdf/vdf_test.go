package vdf

import "testing"

func TestNestedSteamManifest(t *testing.T) {
	doc, err := Parse(`// steam
"LibraryFolders"
{
 "0" { "path" "/mnt/Steam Library" "apps" { "221100" "123" } }
 "1" { "path" "/path/with \"quotes\"" }
}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Child("libraryfolders").Child("0").Get("path"); got != "/mnt/Steam Library" {
		t.Fatal(got)
	}
	if got := doc.Child("libraryfolders").Child("1").Get("path"); got != `/path/with "quotes"` {
		t.Fatal(got)
	}
}

func TestMalformed(t *testing.T) {
	for _, input := range []string{`"a" {`, `"a"`, `"a" "unterminated`, `}`, `"a" "b" "a" "c"`} {
		if _, err := Parse(input); err == nil {
			t.Fatalf("accepted %s", input)
		}
	}
}

func FuzzParse(f *testing.F) {
	f.Add(`"AppWorkshop" { "appid" "221100" }`)
	f.Fuzz(func(t *testing.T, input string) { _, _ = Parse(input) })
}
