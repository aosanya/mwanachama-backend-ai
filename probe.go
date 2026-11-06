package ai

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/aosanya/mwanachama-backend-ai/models"
)

const (
	TestWorking     = "working"
	TestNoKey       = "no key is set for this account"
	TestRefused     = "the model refused the key"
	TestUnreached   = "the model could not be reached"
	TestModelError  = "the model answered with an error"
	TestRedirected  = "the model's address redirected the request, which is not followed"
	TestRateLimited = "the model is limiting this key right now"
	TestForbidden   = "the model forbids this key from making the call"
	probePrompt     = "Reply with the single word OK."
)

type ProbeOutcome int

const (
	ProbeOK ProbeOutcome = iota
	ProbeRefused
	ProbeUnreached
	ProbeError
	ProbeRedirected
	ProbeRateLimited
	ProbeForbidden
)

type ProbeResult struct {
	Outcome ProbeOutcome
	Reply   string
	Elapsed time.Duration

	InputTokens  int
	OutputTokens int
}

type Prober interface {
	Probe(ctx context.Context, a Account, key string) ProbeResult
}

type httpProber struct{ client *http.Client }

func NewHTTPProber() Prober { return httpProber{client: &http.Client{Timeout: 20 * time.Second}} }

func (p httpProber) Probe(ctx context.Context, a Account, key string) ProbeResult {
	started := time.Now()
	reply, out := Call(ctx, p.client, a, key, Request{Prompt: probePrompt, MaxTokens: 8})
	return ProbeResult{Outcome: out, Reply: reply.Text, Elapsed: time.Since(started), InputTokens: reply.InputTokens, OutputTokens: reply.OutputTokens}
}

func WithProber(p Prober) Option {
	return func(m *accountManager) { m.prober = p }
}

func (m *accountManager) TestAccount(ctx context.Context, agencyID, accountID string, in KeyInput) (Account, error) {
	held, err := m.GetAccount(ctx, agencyID, accountID)
	if err != nil {
		return Account{}, err
	}
	if in.Key != "" {
		return m.testTypedKey(ctx, held, in.Key)
	}
	rec := m.probeStoredKey(ctx, held)
	held = m.withTest(held, rec)
	m.recordConnectionTest(ctx, held, rec)
	if err := m.update(ctx, roleAccount, held.ID, held); err != nil {
		return Account{}, err
	}
	return held, nil
}

func (m *accountManager) testTypedKey(ctx context.Context, held Account, key string) (Account, error) {
	if strings.TrimSpace(key) == "" || len(key) > maxKeyBytes {
		return Account{}, ErrInvalidKey
	}
	rec := m.probeWith(ctx, held, key)
	m.recordConnectionTest(ctx, held, rec)
	return m.withTest(held, rec), nil
}

func (m *accountManager) recordConnectionTest(ctx context.Context, a Account, rec testRecord) {
	if rec.result != TestWorking {
		return
	}
	_, _ = m.RecordUsage(context.WithoutCancel(ctx), a.AgencyID, UsageInput{AccountID: a.ID, TokensIn: rec.tokensIn, TokensOut: rec.tokensOut, Kind: models.KindConnectionTest})
}

func (m *accountManager) withTest(a Account, rec testRecord) Account {
	a.LastTestResult, a.LastTestPrompt, a.LastTestReply, a.LastTestMs = rec.result, rec.prompt, rec.reply, rec.ms
	a.LastTestedAt = m.now()
	return a
}

type testRecord struct {
	result string
	prompt string
	reply  string
	ms     int

	tokensIn  int
	tokensOut int
}

func (m *accountManager) probeStoredKey(ctx context.Context, a Account) testRecord {
	key, err := m.AccountKey(ctx, a.AgencyID, a.ID)
	if err != nil || key == "" {
		return testRecord{result: TestNoKey}
	}
	return m.probeWith(ctx, a, key)
}

func (m *accountManager) probeWith(ctx context.Context, a Account, key string) testRecord {
	prober := m.prober
	if prober == nil {
		prober = NewHTTPProber()
	}
	got := prober.Probe(ctx, a, key)
	rec := testRecord{result: resultOf(got.Outcome), prompt: probePrompt, ms: wholeMilliseconds(got.Elapsed), tokensIn: got.InputTokens, tokensOut: got.OutputTokens}
	if got.Outcome == ProbeOK {
		rec.reply = shownReply(got.Reply, key)
	}
	return rec
}

func resultOf(out ProbeOutcome) string {
	switch out {
	case ProbeOK:
		return TestWorking
	case ProbeRefused:
		return TestRefused
	case ProbeUnreached:
		return TestUnreached
	case ProbeRedirected:
		return TestRedirected
	case ProbeRateLimited:
		return TestRateLimited
	case ProbeForbidden:
		return TestForbidden
	}
	return TestModelError
}
