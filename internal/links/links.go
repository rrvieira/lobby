// Package links reads the links file: the hosts the services run on, the
// sections of links in each, in the order they are shown, and the links.
package links

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

// Page is the links file, as the page shows it.
type Page struct {
	// Title names the page, e.g. after the server.
	Title string `json:"title,omitempty"`
	Hosts []Host `json:"hosts"`
}

// Host is a machine the services of its sections run on.
type Host struct {
	// Name heads the host's panel. A file of sections alone gives a single
	// host without one, which the page shows without a panel.
	Name string `json:"name,omitempty"`
	// Address is how its links by port reach it: a name or an IP address,
	// without a port. None means the host the page is opened from.
	Address  string    `json:"address,omitempty"`
	Sections []Section `json:"sections"`
}

// Section is a group of links, under a heading when it has a name.
type Section struct {
	Name  string `json:"name,omitempty"`
	Links []Link `json:"links"`
}

// Link leads to a service on its host, at Port and Path, or elsewhere, at
// URL.
type Link struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Port        int    `json:"port,omitempty"`
	Path        string `json:"path,omitempty"`
	URL         string `json:"url,omitempty"`
	// Icon is the path of the link's icon on its host, or its full URL, for
	// a service whose icon isn't /favicon.ico or /favicon.svg.
	Icon string `json:"icon,omitempty"`
}

// file is the links file as written: hosts, or the sections of a single
// host, the format before hosts.
type file struct {
	Title    string    `json:"title"`
	Hosts    []Host    `json:"hosts"`
	Sections []Section `json:"sections"`
}

// Load reads and checks the links file at path.
func Load(path string) (Page, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Page{}, err
	}
	p, err := Parse(data)
	if err != nil {
		return Page{}, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

// Parse reads and checks a links file. It reports every problem at once,
// with blanks around the values trimmed.
func Parse(data []byte) (Page, error) {
	var f file
	d := json.NewDecoder(bytes.NewReader(data))
	// A misspelled field would otherwise be silently left out.
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil {
		return Page{}, decodeError(data, err)
	}
	end := d.InputOffset()
	if err := d.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		rest := data[end:]
		end += int64(len(rest) - len(bytes.TrimLeft(rest, " \t\r\n")))
		return Page{}, fmt.Errorf("%s: more after the end of the JSON object", position(data, end))
	}

	var problems []string
	add := func(where, format string, args ...any) {
		problems = append(problems, where+": "+fmt.Sprintf(format, args...))
	}
	p := Page{Title: strings.TrimSpace(f.Title), Hosts: f.Hosts}
	switch {
	case f.Hosts != nil && f.Sections != nil:
		add("the file", "has both hosts and sections: put the sections in a host")
	case f.Hosts == nil:
		p.Hosts = []Host{{Sections: f.Sections}}
	}

	hosts := map[string]bool{}
	for i := range p.Hosts {
		h := &p.Hosts[i]
		h.Name = strings.TrimSpace(h.Name)
		h.Address = strings.TrimSpace(h.Address)
		where := ""
		if f.Hosts != nil {
			where = fmt.Sprintf("host %d", i+1)
			if h.Name == "" {
				add(where, "no name")
			} else {
				where = fmt.Sprintf("host %q", h.Name)
				if hosts[strings.ToLower(h.Name)] {
					add(where, "twice")
				}
				hosts[strings.ToLower(h.Name)] = true
			}
			if h.Address != "" && !isHost(h.Address) {
				add(where, "address %q is not a name or an IP address alone, without a scheme, port or path", h.Address)
			}
		}
		if h.Sections == nil {
			h.Sections = []Section{}
		}
		checkSections(h.Sections, where, add)
	}
	if len(problems) > 0 {
		return Page{}, fmt.Errorf("invalid links:\n- %s", strings.Join(problems, "\n- "))
	}
	return p, nil
}

// checkSections trims the sections of a host, named by where, and adds
// their problems.
func checkSections(sections []Section, where string, add func(where, format string, args ...any)) {
	in := func(what string) string {
		if where == "" {
			return what
		}
		return where + ", " + what
	}
	names := map[string]bool{}
	for i := range sections {
		s := &sections[i]
		s.Name = strings.TrimSpace(s.Name)
		at := in(fmt.Sprintf("section %d", i+1))
		if s.Name != "" {
			at = in(fmt.Sprintf("section %q", s.Name))
			if names[strings.ToLower(s.Name)] {
				add(at, "twice")
			}
			names[strings.ToLower(s.Name)] = true
		}
		if s.Links == nil {
			s.Links = []Link{}
		}
		links := map[string]bool{}
		for j := range s.Links {
			l := &s.Links[j]
			trim(l)
			lat := fmt.Sprintf("%s, link %d", at, j+1)
			if l.Name == "" {
				add(lat, "no name")
			} else {
				lat = fmt.Sprintf("%s, link %q", at, l.Name)
				if links[strings.ToLower(l.Name)] {
					add(lat, "twice")
				}
				links[strings.ToLower(l.Name)] = true
			}
			for _, problem := range check(*l) {
				add(lat, "%s", problem)
			}
		}
	}
}

// isHost tells whether s is a host name or an IP address alone, which the
// page puts in http://<s>:<port>.
func isHost(s string) bool {
	u, err := url.Parse("http://" + s)
	return err == nil && u.Host == s && u.Port() == "" && u.Hostname() != "" &&
		u.Path == "" && u.User == nil && !strings.HasSuffix(s, ":")
}

func trim(l *Link) {
	l.Name = strings.TrimSpace(l.Name)
	l.Description = strings.TrimSpace(l.Description)
	l.Path = strings.TrimSpace(l.Path)
	l.URL = strings.TrimSpace(l.URL)
	l.Icon = strings.TrimSpace(l.Icon)
}

// check returns what is wrong with where l leads.
func check(l Link) []string {
	var problems []string
	switch {
	case l.Port == 0 && l.URL == "":
		problems = append(problems, "needs a port or a url")
	case l.Port != 0 && l.URL != "":
		problems = append(problems, "has both a port and a url: keep one")
	case l.URL != "":
		if !isWebURL(l.URL) {
			problems = append(problems, fmt.Sprintf("url %q is not a full http or https address", l.URL))
		}
		if l.Path != "" {
			problems = append(problems, "has a path, which goes with a port: put it in the url")
		}
	default:
		if l.Port < 1 || l.Port > 65535 {
			problems = append(problems, fmt.Sprintf("port %d is not between 1 and 65535", l.Port))
		}
		if l.Path != "" && !strings.HasPrefix(l.Path, "/") {
			problems = append(problems, fmt.Sprintf("path %q does not start with /", l.Path))
		}
	}
	if l.Icon != "" && !strings.HasPrefix(l.Icon, "/") && !isWebURL(l.Icon) {
		problems = append(problems, fmt.Sprintf("icon %q is neither a path starting with / nor a full http or https address", l.Icon))
	}
	return problems
}

// isWebURL tells whether s is an absolute http or https URL, which rules out
// javascript: and the like in the page's links.
func isWebURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// decodeError tells where in data a decoding error is, since the file is
// edited by hand.
func decodeError(data []byte, err error) error {
	if se, ok := errors.AsType[*json.SyntaxError](err); ok {
		// The offending byte is the last one read.
		return fmt.Errorf("%s: %v", position(data, se.Offset-1), se)
	}
	if te, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		// Offset is past the value: this points at its end.
		return fmt.Errorf("%s: %s should be %s, not %s", position(data, te.Offset-1), te.Field, te.Type, te.Value)
	}
	if errors.Is(err, io.EOF) {
		return errors.New("empty file")
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return errors.New("the file ends in the middle of the JSON")
	}
	// Unknown fields, which encoding/json reports without a position.
	return err
}

// position returns the line and column, from 1, of the byte at offset in
// data.
func position(data []byte, offset int64) string {
	offset = min(max(offset, 0), int64(len(data)))
	before := data[:offset]
	line := bytes.Count(before, []byte("\n")) + 1
	col := int(offset) - bytes.LastIndexByte(before, '\n')
	return fmt.Sprintf("line %d, column %d", line, col)
}
