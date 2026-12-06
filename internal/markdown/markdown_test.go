// Copyright (C) Damien Dart, <damiendart@pobox.com>.
// This file is distributed under the MIT licence. For more information,
// please refer to the accompanying "LICENCE" file.

package markdown

import (
	"bytes"
	"fmt"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func TestParseWikilinks(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		in   string
		want string
	}{
		{
			"<p>This is a test [[wikilink]]!</p>",
			`<p>This is a test <a class="wikilink" href="/wikilink">wikilink</a>!</p>`,
		},
		{
			"<p>This is a test [[../wikilink]]!</p>",
			`<p>This is a test <a class="wikilink" href="../wikilink">../wikilink</a>!</p>`,
		},
		{
			"<p>This is a test [[wikilink|Wikilink]]!</p>",
			`<p>This is a test <a class="wikilink" href="/wikilink">Wikilink</a>!</p>`,
		},
		{
			"<p>This is a test [[../wikilink|Wikilink]]!</p>",
			`<p>This is a test <a class="wikilink" href="../wikilink">Wikilink</a>!</p>`,
		},
		{
			"<p>This is not a [[wikilink</p><p>]]!</p>",
			`<p>This is not a [[wikilink</p><p>]]!</p>`,
		},
	}

	for _, tc := range testCases {
		t.Run(
			fmt.Sprintf("processes %q correctly", tc.in),
			func(t *testing.T) {
				t.Parallel()

				fragments, err := html.ParseFragment(
					bytes.NewBufferString(tc.in),
					&html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div},
				)
				if err != nil {
					t.Fatal(err)
				}

				buf := bytes.NewBuffer(nil)
				for _, f := range fragments {
					parseWikilinks(f)
					if err := html.Render(buf, f); err != nil {
						t.Fatal(err)
					}
				}

				if buf.String() != tc.want {
					t.Errorf("Got %#v, want %#v", buf.String(), tc.want)
				}
			},
		)
	}
}
