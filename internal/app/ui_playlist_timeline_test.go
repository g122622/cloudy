package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

// Clicking a date after filtering scrolls to the song that starts that month in the results.
func TestPlaylistTimelineJump(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Motion = "off"
	a.route = route{page: pagePlaylist, ref: neteaseRef(42)}
	pl := &music.Playlist{ID: "42", Name: "歌单"}
	for i := range 120 {
		month := time.Month(12 - i/40)
		when := time.Date(2024, month, 15, 12, 0, 0, 0, time.Local).UnixMilli()
		name := fmt.Sprintf("歌曲 %d", i)
		if i%2 == 1 {
			name = "保留 " + name
		}
		id := int64(i + 1)
		pl.Tracks = append(pl.Tracks, fixtureTrack(id, music.Track{Name: name}))
		pl.TrackIDs = append(pl.TrackIDs, fixtureID(id))
		pl.TrackAddedAt = append(pl.TrackAddedAt, when)
	}
	a.playlists[neteaseRef(42)] = pl
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("在列表内搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("保留")
	tt.Frame()
	if len(a.shownTracks) != 60 {
		t.Fatalf("search showed %d songs, want 60", len(a.shownTracks))
	}
	const target = 20
	row := a.trackRow[target]
	if _, last := a.trackList.Visible(); last >= row {
		t.Fatalf("target row %d was already visible", row)
	}
	if err := tt.Click("跳到 2024 年 11 月加入的歌曲"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	first, last := a.trackList.Visible()
	if a.shownTracks[target].ID != "42" || row < first || row > last {
		t.Fatalf("target track %d, row %d, visible [%d, %d]", a.shownTracks[target].ID, row, first, last)
	}
	if err := tt.Click("跳到 2024 年 12 月加入的歌曲"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, last := a.trackList.Visible(); last >= row {
		t.Fatalf("jumping back left the November row %d in view", row)
	}
}

// Custom playlist order can mix months; sorting uses membership dates and leaves unknown dates at the end.
func TestPlaylistTimelineDateOrder(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Motion = "off"
	a.route = route{page: pagePlaylist, ref: neteaseRef(42)}
	jan := time.Date(2024, 1, 15, 12, 0, 0, 0, time.Local).UnixMilli()
	feb := time.Date(2024, 2, 15, 12, 0, 0, 0, time.Local).UnixMilli()
	mar := time.Date(2024, 3, 15, 12, 0, 0, 0, time.Local).UnixMilli()
	pl := &music.Playlist{
		ID: "42", Tracks: []music.Track{fixtureSong(1), fixtureSong(2), fixtureSong(3), fixtureSong(4)},
		TrackIDs: []string{"3", "1", "2", "5"}, TrackAddedAt: []int64{feb, mar, jan, mar},
	}
	a.playlists[neteaseRef(42)] = pl
	if got := a.plView.timelineMonths(a.listShown(pl.Tracks)); len(got) != 0 {
		t.Fatalf("custom order showed timeline months %+v", got)
	}
	tt := ui.NewTester(a.view, 1200, 800)
	if err := chooseItem(tt, "排序", "按加入时间"); err != nil {
		t.Fatal(err)
	}
	shown := a.shownTracks
	for i, want := range []int64{1, 3, 2, 4} {
		if shown[i].ID != fixtureID(want) {
			t.Fatalf("song at %d = %s, want %s", i, shown[i].ID, fixtureID(want))
		}
	}
	if got := a.plView.timelineMonths(shown); len(got) != 3 || got[1].at != 1 {
		t.Fatalf("timeline months %+v", got)
	}
	pl.TrackAddedAt = slices.Clone(pl.TrackAddedAt)
	pl.TrackAddedAt[0] = mar + 1
	if updated := a.listShown(pl.Tracks); updated[0].ID != "3" {
		t.Fatalf("refreshed playlist starts with %s, want 3", updated[0].ID)
	}
}
