package datatable

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(view func(), width, height int) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(width), float32(height))
}

func find(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("missing %q in %v", text, tt.Texts())
	}
	return r
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
}

func TestPayments(t *testing.T) {
	tt := preview(Demo, 638, 420)
	// The actions column (55 wide) ends the table; the ghost icon button sits
	// 8 inside it, as the docs' 55px actions cell with p-2.
	if menu := find(t, tt, "Open menu"); menu.X < 562 || menu.X+menu.W > 618 {
		t.Fatalf("row action not aligned with table end: %v", menu)
	}
	click(t, tt, "Select row")
	find(t, tt, "1 of 5 row(s) selected.")
	click(t, tt, "Email")
	if find(t, tt, payments[0].Email).Y <= find(t, tt, payments[1].Email).Y {
		t.Fatal("email sort did not change row order")
	}
	click(t, tt, "Open menu")
	click(t, tt, "Copy payment ID")
	if tt.Clipboard() != payments[1].ID {
		t.Fatalf("copied %q after sorting", tt.Clipboard())
	}
	tt.ClickAt(ui.Point{X: 80, Y: 36})
	tt.Type("KEN")
	tt.Frame()
	find(t, tt, "1 of 1 row(s) selected.")
	tt.Type("zzz")
	tt.Frame()
	find(t, tt, "No results.")
	find(t, tt, "0 of 0 row(s) selected.")
}

func TestColumnVisibility(t *testing.T) {
	tt := preview(Demo, 638, 420)
	click(t, tt, "Columns")
	// The first dropdown item shares its label with the table header.
	button := find(t, tt, "Columns")
	tt.ClickAt(ui.Point{X: button.X, Y: button.Y + button.H + 28})
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Status") || tt.HasText("Success") {
		t.Fatalf("hiding Status should remove both header and cells: %v", tt.Texts())
	}
	find(t, tt, payments[0].Email)
	click(t, tt, "Columns")
	click(t, tt, "Status")
	find(t, tt, "Success")
}

func TestPageSelection(t *testing.T) {
	tt := preview(Pagination, 638, 338)
	click(t, tt, "Select all")
	find(t, tt, "3 of 5 row(s) selected.")
	click(t, tt, "Next")
	find(t, tt, payments[4].Email)
	click(t, tt, "Select all")
	find(t, tt, "5 of 5 row(s) selected.")
	click(t, tt, "Previous")
	click(t, tt, "Select all")
	find(t, tt, "2 of 5 row(s) selected.")
	click(t, tt, "Next")
	tt.ClickAt(ui.Point{X: 80, Y: 36})
	tt.Type("example")
	tt.Frame()
	find(t, tt, payments[0].Email)
}

func TestNarrowTable(t *testing.T) {
	tt := preview(Demo, 340, 420)
	tt.Scroll(ui.Point{X: 160, Y: 140}, 260, 0)
	tt.Advance(500 * time.Millisecond)
	click(t, tt, "Open menu")
	click(t, tt, "View payment details")
	find(t, tt, "Close")
}

func TestRTL(t *testing.T) {
	tt := preview(RTL, 638, 420)
	find(t, tt, arabic.currency(316))
	if find(t, tt, arabic.status).X <= find(t, tt, arabic.amount).X {
		t.Fatal("expected status on the right of amount")
	}
	click(t, tt, arabic.menu)
	click(t, tt, arabic.customer)
	find(t, tt, arabic.close)
}
