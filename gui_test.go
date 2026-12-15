// Copyright 2014 The gocui Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gocui

import "testing"

func TestDrawTitleUsesTerminalColumns(t *testing.T) {
	g, err := NewGui(OutputNormal)
	if err != nil {
		t.Skipf("terminal unavailable: %v", err)
	}
	t.Cleanup(g.Close)
	if g.maxX < 13 || g.maxY < 4 {
		t.Skipf("terminal is too small: %dx%d", g.maxX, g.maxY)
	}

	for _, tc := range []struct {
		name, title string
		left, right int
		first       int
		want        string
	}{
		{"ASCII", "HELP", 0, 12, 2, "HELP"},
		{"multibyte narrow", "ÉTAT", 0, 12, 2, "ÉTAT"},
		{"wide", "文A", 0, 12, 2, "文─A"},
		{"zero-width mark", "e\u0301!", 0, 12, 2, "e!"},
		{"clipped wide right edge", "A文", 0, 5, 2, "A─"},
		{"clipped wide left edge", "文A", -3, 12, 1, "A"},
		{"clipped terminal edge", "文", g.maxX - 3, g.maxX + 3, g.maxX - 1, "─"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, err := g.SetView(tc.name, tc.left, 0, tc.right, 3)
			if err != ErrUnknownView {
				t.Fatal(err)
			}
			v.Title = tc.title
			if err := g.drawFrameEdges(v, ColorDefault, ColorDefault); err != nil {
				t.Fatal(err)
			}
			if err := g.drawTitle(v, ColorDefault, ColorDefault); err != nil {
				t.Fatal(err)
			}
			var got []rune
			for i := range []rune(tc.want) {
				ch, err := g.Rune(tc.first+i, v.y0)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, ch)
			}
			if string(got) != tc.want {
				t.Errorf("title cells = %q, want %q", string(got), tc.want)
			}
		})
	}
}
