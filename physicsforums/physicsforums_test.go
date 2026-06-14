package physicsforums_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/physicsforums-cli/physicsforums"
)

const testHTML = `
<div class="structItem structItem--thread is-prefix91" data-author="user1">
  <div class="structItem-cell structItem-cell--main">
    <div class="structItem-title">
      <a href="/threads/sound-waves-on-the-sun.1085269/" class="" data-tp-primary="on" data-preview-url="/preview">
        Sound waves on the Sun
      </a>
    </div>
    <div class="structItem-minor">
      <ul class="structItem-parts">
        <li class="structItem-startDate">
          <time class="u-dt" datetime="2026-05-24T18:47:59-0500">May 24, 2026</time>
        </li>
      </ul>
    </div>
  </div>
  <div class="structItem-cell structItem-cell--meta">
    <dl class="pairs pairs--justified"><dt>Replies</dt><dd>10</dd></dl>
    <dl class="pairs pairs--justified structItem-minor"><dt>Views</dt><dd>634</dd></dl>
  </div>
</div>
<div class="structItem structItem--thread" data-author="user2">
  <div class="structItem-cell structItem-cell--main">
    <div class="structItem-title">
      <a href="/threads/quantum-entanglement-basics.1085270/" class="" data-tp-primary="on" data-preview-url="/preview">
        Quantum Entanglement Basics
      </a>
    </div>
    <div class="structItem-minor">
      <ul class="structItem-parts">
        <li class="structItem-startDate">
          <time class="u-dt" datetime="2026-05-20T10:00:00-0500">May 20, 2026</time>
        </li>
      </ul>
    </div>
  </div>
  <div class="structItem-cell structItem-cell--meta">
    <dl class="pairs pairs--justified"><dt>Replies</dt><dd>25</dd></dl>
    <dl class="pairs pairs--justified structItem-minor"><dt>Views</dt><dd>1234</dd></dl>
  </div>
</div>
`

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/forums/quantum-physics/" {
			_, _ = w.Write([]byte(testHTML))
			return
		}
		http.NotFound(w, r)
	}))
}

func TestList(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	cfg := physicsforums.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := physicsforums.NewClient(cfg)
	threads, err := c.List(context.Background(), "quantum-physics", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 2 {
		t.Fatalf("got %d threads, want 2", len(threads))
	}

	first := threads[0]
	if first.ID != 1085269 {
		t.Errorf("ID = %d, want 1085269", first.ID)
	}
	if first.Title != "Sound waves on the Sun" {
		t.Errorf("Title = %q, want %q", first.Title, "Sound waves on the Sun")
	}
	if first.Date != "2026-05-24" {
		t.Errorf("Date = %q, want %q", first.Date, "2026-05-24")
	}
	if first.Replies != 10 {
		t.Errorf("Replies = %d, want 10", first.Replies)
	}
	if first.Views != 634 {
		t.Errorf("Views = %d, want 634", first.Views)
	}
	if first.Rank != 1 {
		t.Errorf("Rank = %d, want 1", first.Rank)
	}
	if first.Forum != "quantum-physics" {
		t.Errorf("Forum = %q, want %q", first.Forum, "quantum-physics")
	}
}

func TestListLimit(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	cfg := physicsforums.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := physicsforums.NewClient(cfg)
	threads, err := c.List(context.Background(), "quantum-physics", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 1 {
		t.Fatalf("got %d threads, want 1", len(threads))
	}
}

func TestForums(t *testing.T) {
	forums := physicsforums.Forums()
	if len(forums) < 5 {
		t.Fatalf("got %d forums, want >= 5", len(forums))
	}
	first := forums[0]
	if first.ID != 61 {
		t.Errorf("first forum ID = %d, want 61", first.ID)
	}
}
