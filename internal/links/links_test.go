package links

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse([]byte(`{
		"title": " Home server ",
		"hosts": [
			{"name": " NAS ", "sections": [
				{"name": "Media", "links": [
					{"name": "Plex", "description": " Movies and TV ", "port": 32400, "path": "/web"},
					{"name": "Radarr", "port": 7878}
				]},
				{"name": "Elsewhere", "links": [
					{"name": "Router", "url": "https://router.lan/", "icon": "/favicon.png"},
					{"name": "Docs", "url": "http://docs.lan", "icon": "https://cdn.lan/docs.svg"}
				]},
				{"name": "Empty"}
			]},
			{"name": "Pi", "address": " pi.lan ", "sections": [
				{"links": [{"name": "Pi-hole", "port": 80, "path": "/admin/"}]},
				{"links": [{"name": "Other", "port": 8080}]}
			]},
			{"name": "IPv4", "address": "192.168.1.2"},
			{"name": "IPv6", "address": "[fd00::2]"}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	want := Page{
		Title: "Home server",
		Hosts: []Host{
			{Name: "NAS", Sections: []Section{
				{Name: "Media", Links: []Link{
					{Name: "Plex", Description: "Movies and TV", Port: 32400, Path: "/web"},
					{Name: "Radarr", Port: 7878},
				}},
				{Name: "Elsewhere", Links: []Link{
					{Name: "Router", URL: "https://router.lan/", Icon: "/favicon.png"},
					{Name: "Docs", URL: "http://docs.lan", Icon: "https://cdn.lan/docs.svg"},
				}},
				{Name: "Empty", Links: []Link{}},
			}},
			{Name: "Pi", Address: "pi.lan", Sections: []Section{
				{Links: []Link{{Name: "Pi-hole", Port: 80, Path: "/admin/"}}},
				{Links: []Link{{Name: "Other", Port: 8080}}},
			}},
			{Name: "IPv4", Address: "192.168.1.2", Sections: []Section{}},
			{Name: "IPv6", Address: "[fd00::2]", Sections: []Section{}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// A file of sections alone, as before hosts, is a single host without a
// name.
func TestParseSections(t *testing.T) {
	got, err := Parse([]byte(`{"sections": [{"name": "Media", "links": [{"name": "Plex", "port": 32400}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := Page{Hosts: []Host{{Sections: []Section{{Name: "Media", Links: []Link{{Name: "Plex", Port: 32400}}}}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestParseEmpty(t *testing.T) {
	for _, data := range []string{`{}`, `{"hosts": []}`, `{"sections": []}`} {
		got, err := Parse([]byte(data))
		if err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		// The page gets lists, not null.
		if got.Hosts == nil {
			t.Errorf("%s: Hosts is nil", data)
		}
		for _, h := range got.Hosts {
			if h.Sections == nil {
				t.Errorf("%s: Sections is nil", data)
			}
		}
	}
}

func TestParseProblems(t *testing.T) {
	tests := []struct {
		name string
		json string
		want []string
	}{
		{
			name: "names",
			json: `{"sections": [
				{"name": " ", "links": [{"port": 80}]},
				{"name": "Media", "links": [{"name": "Plex", "port": 1}, {"name": "plex", "port": 2}]},
				{"name": "media"}
			]}`,
			want: []string{
				"section 1, link 1: no name",
				`section "Media", link "plex": twice`,
				`section "media": twice`,
			},
		},
		{
			name: "hosts",
			json: `{"hosts": [
				{"sections": [{"links": [{"name": "A", "port": 0}]}]},
				{"name": "NAS", "address": "nas.lan:80"},
				{"name": "nas", "address": "http://nas.lan"},
				{"name": "Path", "address": "nas.lan/x"},
				{"name": "Spaces", "address": "a b"},
				{"name": "Pi", "sections": [{"name": "S"}, {"name": "s"}]},
				{"name": "Other", "sections": [{"name": "S"}]}
			]}`,
			want: []string{
				"host 1: no name",
				`host 1, section 1, link "A": needs a port or a url`,
				`host "NAS": address "nas.lan:80" is not a name or an IP address alone`,
				`host "nas": twice`,
				`host "nas": address "http://nas.lan" is not`,
				`host "Path": address "nas.lan/x" is not`,
				`host "Spaces": address "a b" is not`,
				`host "Pi", section "s": twice`,
			},
		},
		{
			name: "hosts and sections",
			json: `{"hosts": [], "sections": []}`,
			want: []string{"has both hosts and sections"},
		},
		{
			name: "where links lead",
			json: `{"sections": [{"name": "S", "links": [
				{"name": "None"},
				{"name": "Both", "port": 80, "url": "http://a"},
				{"name": "Low", "port": -1},
				{"name": "High", "port": 65536},
				{"name": "Relative", "port": 80, "path": "web"},
				{"name": "Script", "url": "javascript:alert(1)"},
				{"name": "No host", "url": "http:///x"},
				{"name": "Path with url", "url": "http://a", "path": "/x"},
				{"name": "Icon", "port": 80, "icon": "favicon.png"}
			]}]}`,
			want: []string{
				`link "None": needs a port or a url`,
				`link "Both": has both a port and a url`,
				`link "Low": port -1 is not between 1 and 65535`,
				`link "High": port 65536 is not between 1 and 65535`,
				`link "Relative": path "web" does not start with /`,
				`link "Script": url "javascript:alert(1)" is not a full http or https address`,
				`link "No host": url "http:///x" is not a full http or https address`,
				`link "Path with url": has a path, which goes with a port`,
				`link "Icon": icon "favicon.png" is neither a path`,
			},
		},
		{
			name: "unknown field",
			json: `{"sections": [{"name": "S", "links": [{"name": "A", "prot": 80}]}]}`,
			want: []string{`unknown field "prot"`},
		},
		{
			name: "syntax",
			json: "{\n  \"sections\": [\n    {\"name\": \"S\",}\n  ]\n}",
			want: []string{"line 3, column 18:"},
		},
		{
			name: "type",
			json: "{\n  \"sections\": [{\"name\": \"S\", \"links\": [{\"name\": \"A\", \"port\": \"80\"}]}]\n}",
			want: []string{"line 2, column 65:", "port should be int, not string"},
		},
		{
			name: "trailing",
			json: `{"sections": []} {}`,
			want: []string{"line 1, column 18: more after the end"},
		},
		{
			name: "empty",
			json: ``,
			want: []string{"empty file"},
		},
		{
			name: "cut short",
			json: `{"sections": [`,
			want: []string{"ends in the middle"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse([]byte(tt.json))
			if err == nil {
				t.Fatal("no error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q\ndoes not contain %q", err, want)
				}
			}
		})
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "links.json")

	if _, err := Load(path); err == nil || !os.IsNotExist(err) {
		t.Errorf("missing file: got %v, want a not-exist error", err)
	}

	if err := os.WriteFile(path, []byte(`{"sections": [{"links": [{"name": ""}]}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.HasPrefix(err.Error(), path+": invalid links") {
		t.Errorf("invalid file: got %v, want it to name the file", err)
	}

	if err := os.WriteFile(path, []byte(`{"title": "Home"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Load(path)
	if err != nil || p.Title != "Home" {
		t.Errorf("got %+v, %v", p, err)
	}
}
