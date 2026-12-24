// Portions copyright (c) 2025-2026 yetone, from Alma
// (https://github.com/yetone/alma), under the MIT License:
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package scene

import (
	"image"
	"math/rand/v2"
	"slices"
	"testing"
)

// Small marks far from each other stay small damage however many they are,
// and most of a page of rows that all changed is one rectangle.
func TestAddRectKeepsSmallMarksSmall(t *testing.T) {
	var marks []image.Rectangle
	for i := range 9 {
		marks = append(marks, image.Rect(40, 100+72*i, 64, 124+72*i))
	}
	marks = append(marks, image.Rect(700, 1500, 860, 1534), image.Rect(1500, 1500, 1548, 1548), image.Rect(1700, 1504, 1760, 1530))
	var damage []image.Rectangle
	for _, m := range marks {
		damage = addRect(damage, m)
	}
	if len(damage) > maxRects {
		t.Errorf("%d rectangles, want %d at most", len(damage), maxRects)
	}
	sum := 0
	for _, d := range damage {
		sum += area(d)
	}
	for _, m := range marks {
		in := false
		for _, d := range damage {
			in = in || m.In(d)
		}
		if !in {
			t.Errorf("%v is in none of %v", m, damage)
		}
	}
	if sum > 40_000 {
		t.Errorf("the damage of 12 marks takes %d pixels: %v", sum, damage)
	}

	damage = nil
	for i := range 40 {
		damage = addRect(damage, image.Rect(600, 60*i, 2000, 60*i+50))
	}
	all := image.Rectangle{}
	for _, d := range damage {
		all = all.Union(d)
	}
	if len(damage) > maxRects || all != image.Rect(600, 0, 2000, 60*39+50) || area(damage[0]) < area(all)/2 {
		t.Errorf("a page of rows changed: %v, want most of it in one rectangle", damage)
	}
}

// Each rectangle given is within the damage, in as many rectangles at most.
func TestAddRectLosesNothing(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		var given, damage []image.Rectangle
		for range 1 + r.IntN(40) {
			x, y := r.IntN(2000), r.IntN(1000)
			b := image.Rect(x, y, x+1+r.IntN(300), y+1+r.IntN(80))
			given, damage = append(given, b), addRect(damage, b)
		}
		if len(damage) > maxRects {
			t.Fatalf("%d rectangles, want %d at most", len(damage), maxRects)
		}
		for _, b := range given {
			if !slices.ContainsFunc(damage, b.In) {
				t.Fatalf("%v is in none of %v", b, damage)
			}
		}
	}
}
