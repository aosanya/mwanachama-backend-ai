package ai

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/aosanya/mwanachama-backend-shared/identity"
	"github.com/aosanya/mwanachama-backend-shared/spec"
	"github.com/aosanya/mwanachama-backend-shared/specstore"

	"github.com/aosanya/mwanachama-backend-ai/models"
)

type (
	Account  = models.Account
	KeyInput = models.KeyInput
)

type AccountManager interface {
	CreateAccount(ctx context.Context, agencyID string, in Account) (Account, error)
	ListAccounts(ctx context.Context, agencyID string) ([]Account, error)
	GetAccount(ctx context.Context, agencyID, accountID string) (Account, error)
	UpdateAccount(ctx context.Context, agencyID, accountID string, in Account) (Account, error)
	DeleteAccount(ctx context.Context, agencyID, accountID string) (Account, error)
	SetAccountLimits(ctx context.Context, agencyID, accountID string, in Limits) (Account, error)
	SetDefaultAccount(ctx context.Context, agencyID, accountID string) (Account, error)
	GetDefaultAccount(ctx context.Context, agencyID string) (Account, error)
	SetAccountKey(ctx context.Context, agencyID, accountID string, in KeyInput) (Account, error)
	TestAccount(ctx context.Context, agencyID, accountID string, in KeyInput) (Account, error)
	ChatAccount(ctx context.Context, agencyID, accountID string, in ChatInput) (ChatReply, error)
	ChatAccountAs(ctx context.Context, agencyID, accountID, personID string, in ChatInput) (ChatReply, error)
	GetAssistantLimits(ctx context.Context, agencyID string) (AssistantLimits, error)
	SetAssistantLimits(ctx context.Context, agencyID string, in AssistantLimits) (AssistantLimits, error)
	MyAssistantUsage(ctx context.Context, agencyID, personID string) (AssistantUsage, error)
	CheckPersonShare(ctx context.Context, agencyID, personID string) error
}

type KeyReader interface {
	AccountKey(ctx context.Context, agencyID, accountID string) (string, error)
}

type Manager interface {
	AccountManager
	RoleManager
	UsageManager
	ModelManager
	ChatModelManager
	KeyReader
	identity.Owner
}

type Option func(*accountManager)

func WithOwnerCheck(isOwner func(ctx context.Context, personID string) (bool, error)) Option {
	return func(m *accountManager) {
		m.isOwner = isOwner
	}
}
func WithMasterKey(master []byte) Option {
	return func(m *accountManager) { m.master = master }
}

func WithBaseURLPolicy(policy func(baseURL string) error) Option {
	return func(m *accountManager) { m.baseURLPolicy = policy }
}

type accountManager struct {
	st            *store
	now           func() string
	master        []byte
	prober        Prober
	lister        ModelLister
	clock         func() time.Time
	source        InstructionSource
	baseURLPolicy func(string) error
	chat          chatSettings
	holds         requestHolds
	isOwner       func(ctx context.Context, personID string) (bool, error)
}

type accountKeyRow struct {
	ID        string
	AgencyID  string
	Sealed    string
	UpdatedAt string
}

func NewManager(db *gorm.DB, s *spec.Spec, opts ...Option) (Manager, error) {
	if db == nil {
		return nil, fmt.Errorf("NewManager: db must not be nil")
	}
	st, err := newStore(db, s, map[string]any{
		roleAccount:         models.Account{},
		roleAccountKey:      accountKeyRow{},
		roleUsage:           models.Usage{},
		roleUsageDay:        models.UsageDay{},
		roleTestRunUsage:    models.TestRunUsage{},
		roleAIRole:          models.AIRole{},
		roleRevision:        models.AIRoleRevision{},
		roleModelEntry:      models.ModelEntry{},
		roleChatPick:        models.ChatPick{},
		roleAssistantLimits: models.AssistantLimits{},
	})
	if err != nil {
		return nil, fmt.Errorf("NewManager: %w", err)
	}
	m := &accountManager{st: st, now: nowStamp}
	for _, opt := range opts {
		opt(m)
	}
	return m, nil
}

func nowStamp() string { return time.Now().UTC().Format(specstore.TimeLayout) }
