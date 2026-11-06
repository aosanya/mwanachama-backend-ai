package ai_test

import (
	"testing"
	"time"

	ai "github.com/aosanya/mwanachama-backend-ai"
	"github.com/aosanya/mwanachama-backend-ai/models"
)

func probedManager(t *testing.T, f *fakeProber) (ai.Manager, ai.Account) {
	t.Helper()
	c := &clockBox{t: time.Date(2026, 11, 3, 13, 3, 0, 0, time.UTC)}
	m, _, _ := newTestManager(t, ai.WithMasterKey(master), ai.WithProber(f), ai.WithClock(c.now))
	a := mustAdd(t, m, "ag-1", "p")
	if _, err := m.SetAccountKey(ctx, "ag-1", a.ID, ai.KeyInput{Key: syntheticKey}); err != nil {
		t.Fatal(err)
	}
	return m, a
}

func connectionTestRequests(t *testing.T, m ai.Manager) (int, int) {
	t.Helper()
	b, err := m.UsageBreakdown(ctx, "ag-1", models.WindowToday, models.GroupByAgent, "", "")
	if err != nil {
		t.Fatal(err)
	}
	requests, others := 0, 0
	for _, r := range b.Rows {
		if r.Kind == models.KindConnectionTest {
			requests += r.Requests
		} else {
			others += r.Requests
		}
	}
	return requests, others
}

func TestAWorkingConnectionTestCountsAsOneRequestOfItsOwnKind(t *testing.T) {
	m, a := probedManager(t, &fakeProber{out: ai.ProbeOK, reply: "OK", inputTokens: 12, outputTokens: 2})
	if _, err := m.TestAccount(ctx, "ag-1", a.ID, ai.KeyInput{}); err != nil {
		t.Fatal(err)
	}
	if got, others := connectionTestRequests(t, m); got != 1 || others != 0 {
		t.Fatalf("connection test requests %d, other requests %d, want 1 and 0", got, others)
	}
	rep, err := m.ListUsage(ctx, "ag-1", a.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range rep.Counts {
		if c.Field == "requests_per_day" && c.Used != 1 {
			t.Errorf("the account counts %d requests today, want 1", c.Used)
		}
		if c.Field == "tokens_per_day" && c.Used != 14 {
			t.Errorf("the account counts %d tokens today, want 14", c.Used)
		}
	}
}

func TestATypedKeyTestCountsToo(t *testing.T) {
	m, a := probedManager(t, &fakeProber{out: ai.ProbeOK, reply: "OK"})
	if _, err := m.TestAccount(ctx, "ag-1", a.ID, ai.KeyInput{Key: syntheticKey}); err != nil {
		t.Fatal(err)
	}
	if got, _ := connectionTestRequests(t, m); got != 1 {
		t.Fatalf("connection test requests %d, want 1", got)
	}
}

func TestATestThatNeverAnsweredCountsNothing(t *testing.T) {
	for name, out := range map[string]ai.ProbeOutcome{"refused": ai.ProbeRefused, "unreached": ai.ProbeUnreached, "error": ai.ProbeError, "limited": ai.ProbeRateLimited} {
		t.Run(name, func(t *testing.T) {
			m, a := probedManager(t, &fakeProber{out: out})
			if _, err := m.TestAccount(ctx, "ag-1", a.ID, ai.KeyInput{}); err != nil {
				t.Fatal(err)
			}
			if got, _ := connectionTestRequests(t, m); got != 0 {
				t.Fatalf("connection test requests %d, want 0", got)
			}
		})
	}
}

func TestATestWithNoKeyCountsNothing(t *testing.T) {
	f := &fakeProber{out: ai.ProbeOK}
	c := &clockBox{t: time.Date(2026, 11, 3, 13, 3, 0, 0, time.UTC)}
	m, _, _ := newTestManager(t, ai.WithMasterKey(master), ai.WithProber(f), ai.WithClock(c.now))
	a := mustAdd(t, m, "ag-1", "p")
	if _, err := m.TestAccount(ctx, "ag-1", a.ID, ai.KeyInput{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := connectionTestRequests(t, m); got != 0 {
		t.Fatalf("connection test requests %d, want 0", got)
	}
}
