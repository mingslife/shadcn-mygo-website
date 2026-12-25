package messagescroller

import (
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRegisteredExamples(t *testing.T) {
	for _, name := range []string{
		"demo", "anchoring", "group-chat", "previous-context", "streaming",
		"opening-position", "load-history", "animation", "commands", "visibility", "scrollable",
	} {
		t.Run(name, func(t *testing.T) {
			view, ok := registry.Get("message-scroller/" + name)
			if !ok {
				t.Fatal("example is not registered")
			}
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
			}, float32(600), float32(700))
			if len(tt.Texts()) == 0 {
				t.Fatal("example rendered no text")
			}
		})
	}
}

func TestCardsAreCentered(t *testing.T) {
	for _, tc := range []struct {
		name  string
		title string
		view  func()
	}{
		{"anchoring", "Anchoring Turns", Anchoring},
		{"group-chat", "Group Chat", GroupChat},
		{"opening-position", "Opening Position", OpeningPosition},
		{"visibility", "Transcript Outline", Visibility},
	} {
		for _, width := range []float32{400, 600} {
			t.Run(tc.name+strconv.Itoa(int(width)), func(t *testing.T) {
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { tc.view() })
				}, float32(int(width)), float32(700))
				title, ok := tt.Find(tc.title)
				if !ok {
					t.Fatalf("%s title not found", tc.title)
				}
				cardWidth := min(float32(384), width-40)
				want := (width-cardWidth)/2 + 20
				if diff := title.X - want; diff < -1 || diff > 1 {
					t.Errorf("title x=%v, want %v for centered %v-wide card", title.X, want, cardWidth)
				}
			})
		}
	}
}

func TestCenteredOutlineTriggerRemainsUsable(t *testing.T) {
	saved := visOutline.Peek()
	visOutline.Set(false)
	defer func() { visOutline.Set(saved) }()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { Visibility() })
	}, float32(600), float32(700))
	title, ok := tt.Find("Transcript Outline")
	if !ok {
		t.Fatal("outline card title not found")
	}
	// The trigger is 12px to the right of the centered 384px card.
	tt.MoveTo(ui.Point{X: (600-384)/2 + 384 + 12 + 18, Y: title.Y - 20 + 280})
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if !visOutline.Get() {
		t.Fatal("outline trigger did not open on hover")
	}
}

func TestChatInitializationAndReset(t *testing.T) {
	st := newChat([]scriptMsg{{true, "one"}, {false, "你好"}, {true, "two"}, {false, "reply"}}, 2)
	if len(st.turns) != 2 || st.next != 2 || st.nextText() != "two" {
		t.Fatalf("initial transcript: %#v, next %d", st.turns, st.next)
	}
	oldFeed := st.feed
	st.preset.Set("Slide Side")
	st.send(time.Now())
	if !st.waiting || st.next != 4 || st.turns[2].entrance != "Slide Side" || st.canSend() {
		t.Fatalf("send did not begin a scripted turn: %#v", st)
	}
	st.reset()
	if st.feed == oldFeed || len(st.turns) != 2 || st.busy() || st.next != 2 {
		t.Fatalf("reset did not restore the transcript and scroll state: %#v", st)
	}
}

func TestPreviousContextStartsWithHistory(t *testing.T) {
	if len(peekChat.turns) != 2 || peekChat.next != 2 {
		t.Fatalf("previous-context starts with %d messages at index %d", len(peekChat.turns), peekChat.next)
	}
}

func TestDemoSendShowsScriptedPrompt(t *testing.T) {
	saved := demoChat
	demoChat = newChat(scrollScript, 0)
	defer func() { demoChat = saved }()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { Demo() })
	}, float32(600), float32(700))
	send, ok := tt.AccessByRole(ui.RoleButton, "Send")
	if !ok {
		t.Fatal("send button not found")
	}
	r := send.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(50 * time.Millisecond)
	if len(demoChat.turns) != 1 || demoChat.turns[0].text != scrollScript[0].text || !demoChat.busy() {
		t.Fatalf("send did not submit the first prompt: %#v", demoChat)
	}
}

func TestSendButtonRetainsBlueAcrossStates(t *testing.T) {
	saved := demoChat
	demoChat = newChat([]scriptMsg{{true, "Question"}, {false, "Answer"}, {true, "Next"}, {false, "Done"}}, 0)
	defer func() {
		components.MessageScrollerRelease(demoChat.feed)
		demoChat = saved
	}()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(Demo)
	}, float32(600), float32(700))
	assertBlue := func(state string) ui.Rect {
		t.Helper()
		send, ok := tt.AccessByRole(ui.RoleButton, "Send")
		if !ok {
			t.Fatal("send button not found")
		}
		r := send.Bounds
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 600
		c := img.RGBAAt(int((r.X+r.W*0.25)*scale), int((r.Y+r.H*0.5)*scale))
		if int(c.B) < int(c.R)+35 {
			t.Fatalf("%s send button is not blue: %v", state, c)
		}
		return r
	}
	r := assertBlue("initial")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(100 * time.Millisecond)
	assertBlue("disabled while sending")
	tt.Advance(time.Second)
	r = assertBlue("enabled after reply")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	assertBlue("disabled after conversation")
}

func TestOtherSendButtonsStayBlueAfterClick(t *testing.T) {
	savedChat, savedProgress := animChat, animProgress
	animChat = newChat(animScript, 0)
	animProgress = map[string]*ui.Animated{}
	defer func() {
		components.MessageScrollerRelease(animChat.feed)
		animChat, animProgress = savedChat, savedProgress
	}()
	for _, tc := range []struct {
		name string
		view func()
	}{
		{"anchoring", Anchoring},
		{"animation", Animation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(tc.view)
			}, float32(600), float32(700))
			assertBlue := func() ui.Rect {
				t.Helper()
				send, ok := tt.AccessByRole(ui.RoleButton, "Send Message")
				if !ok {
					t.Fatal("send button not found")
				}
				r := send.Bounds
				img := tt.Image()
				scale := float32(img.Bounds().Dx()) / 600
				c := img.RGBAAt(int((r.X+r.W*0.25)*scale), int((r.Y+r.H*0.5)*scale))
				if int(c.B) < int(c.R)+35 {
					t.Fatalf("send button is not blue: %v", c)
				}
				return r
			}
			r := assertBlue()
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Advance(100 * time.Millisecond)
			assertBlue()
		})
	}
}

func TestDemoStreamsReply(t *testing.T) {
	saved := demoChat
	demoChat = newChat([]scriptMsg{{true, "Question"}, {false, "A streamed reply."}}, 0)
	defer func() {
		components.MessageScrollerRelease(demoChat.feed)
		demoChat = saved
	}()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { Demo() })
	}, float32(600), float32(700))
	send, ok := tt.AccessByRole(ui.RoleButton, "Send")
	if !ok {
		t.Fatal("send button not found")
	}
	r := send.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(100 * time.Millisecond)
	if len(demoChat.turns) != 1 {
		t.Fatal("reply started before the waiting delay")
	}
	tt.Advance(time.Second)
	if demoChat.busy() || len(demoChat.turns) != 2 || demoChat.turns[1].text != "A streamed reply." {
		t.Fatalf("reply did not finish: %#v", demoChat)
	}
}

func TestAnimationPresets(t *testing.T) {
	for _, preset := range animPresets {
		x, y, scale := entranceTransform(preset, 1)
		if x != 0 || y != 0 || scale != 1 {
			t.Errorf("%s does not finish at rest: %v %v %v", preset, x, y, scale)
		}
	}
	x, y, _ := entranceTransform("Slide Side", 0)
	if x == 0 || y != 0 {
		t.Fatal("Slide Side should begin horizontally displaced")
	}
	x, y, _ = entranceTransform("Slide Up", 0)
	if x != 0 || y == 0 {
		t.Fatal("Slide Up should begin vertically displaced")
	}
}

func TestCommandsMenuStaysOpen(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { Commands() })
	}, float32(600), float32(700))
	if err := tt.Click("Jump to..."); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Conversations") {
		t.Fatalf("jump menu did not remain open: %q", tt.Texts())
	}
}

func TestOpeningPositionTabsFillFooterAndSwitch(t *testing.T) {
	savedPos, savedFeed := openPos.Peek(), openFeed
	openPos.Set(2)
	openFeed = ui.NewScrollState()
	defer func() {
		components.MessageScrollerRelease(openFeed)
		openPos.Set(savedPos)
		openFeed = savedFeed
	}()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { OpeningPosition() })
	}, float32(600), float32(700))
	start, ok := tt.AccessByRole(ui.RoleTab, "start")
	if !ok {
		t.Fatal("start tab not found")
	}
	end, ok := tt.AccessByRole(ui.RoleTab, "end")
	if !ok {
		t.Fatal("end tab not found")
	}
	last, ok := tt.AccessByRole(ui.RoleTab, "last-anchor")
	if !ok {
		t.Fatal("last-anchor tab not found")
	}
	if start.Bounds.W < 100 || start.Bounds.W != end.Bounds.W || end.Bounds.W != last.Bounds.W {
		t.Fatalf("tabs should fill the footer equally: %v, %v, %v", start.Bounds, end.Bounds, last.Bounds)
	}
	if start.Bounds.H != 26 || end.Bounds.H != 26 || last.Bounds.H != 26 {
		t.Fatalf("tabs should fill the track height: %v, %v, %v", start.Bounds, end.Bounds, last.Bounds)
	}
	r := start.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if openPos.Get() != 0 {
		t.Fatalf("start tab did not change opening position: %d", openPos.Get())
	}
}

func TestOpeningPositionTabsPreserveSelectedPosition(t *testing.T) {
	savedPos, savedFeed := openPos.Peek(), openFeed
	openPos.Set(2)
	openFeed = ui.NewScrollState()
	defer func() {
		components.MessageScrollerRelease(openFeed)
		openPos.Set(savedPos)
		openFeed = savedFeed
	}()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { OpeningPosition() })
	}, float32(600), float32(700))
	tt.Advance(time.Second)
	initialAnchorY := openFeed.Y()
	for _, step := range []struct {
		name string
		pos  int
	}{
		{"start", 0}, {"end", 1}, {"last-anchor", 2}, {"start", 0},
	} {
		tab, ok := tt.AccessByRole(ui.RoleTab, step.name)
		if !ok {
			t.Fatalf("%s tab not found", step.name)
		}
		r := tab.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(2 * time.Second)
		if openPos.Get() != step.pos || openFeed.MaxY() <= 1 {
			t.Fatalf("%s: selected %d, y=%v max=%v", step.name, openPos.Get(), openFeed.Y(), openFeed.MaxY())
		}
		switch step.pos {
		case 0:
			if openFeed.Y() > 1 {
				t.Errorf("start drifted to %v (max %v)", openFeed.Y(), openFeed.MaxY())
			}
		case 1:
			if openFeed.Y() < openFeed.MaxY()-1 {
				t.Errorf("end stopped at %v (max %v)", openFeed.Y(), openFeed.MaxY())
			}
		case 2:
			visible := components.MessageScrollerVisible(openFeed)
			if len(visible) == 0 || visible[0] == "open-1" || openFeed.Y() < initialAnchorY-1 || openFeed.Y() > initialAnchorY+1 {
				t.Errorf("last-anchor y=%v, initial=%v, visible=%v", openFeed.Y(), initialAnchorY, visible)
			}
		}
	}
}

func TestAnchorRoleSwitch(t *testing.T) {
	savedTurns, savedFeed, savedOnUser, savedIdx := anchorTurns, anchorFeed, anchorOnUser.Peek(), anchorIdx
	anchorTurns, anchorFeed, anchorIdx = nil, ui.NewScrollState(), 0
	anchorOnUser.Set(true)
	defer func() {
		components.MessageScrollerRelease(anchorFeed)
		anchorTurns, anchorFeed, anchorIdx = savedTurns, savedFeed, savedIdx
		anchorOnUser.Set(savedOnUser)
	}()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { Anchoring() })
	}, float32(600), float32(700))
	if err := tt.Click("Assistant"); err != nil {
		t.Fatal(err)
	}
	if anchorOnUser.Peek() {
		t.Fatal("assistant toggle did not change the anchor role")
	}
	if err := tt.Click("User"); err != nil {
		t.Fatal(err)
	}
	if !anchorOnUser.Peek() {
		t.Fatal("user toggle did not change the anchor role")
	}
}

func TestAnimationPresetSelect(t *testing.T) {
	saved := animChat
	animChat = newChat(animScript, 0)
	animChat.preset.Set("Fade")
	defer func() {
		components.MessageScrollerRelease(animChat.feed)
		animChat = saved
	}()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { Animation() })
	}, float32(600), float32(700))
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Animation preset")
	if !ok {
		t.Fatal("animation preset selector not found")
	}
	r := trigger.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if err := tt.Click("Slide Up"); err != nil {
		t.Fatal(err)
	}
	if animChat.preset.Get() != "Slide Up" {
		t.Fatalf("animation preset did not change: %q", animChat.preset.Get())
	}
}
