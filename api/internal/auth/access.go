// Package auth signs users in through Supabase and checks every request against Go's own sessions.
package auth

import (
	"encoding/json"
	"slices"

	"github.com/danielgtaylor/huma/v2"
)

// Access is who may call a route. Every route declares one; a route without fails the permission test.
type Access struct {
	Public bool `json:"public,omitempty"`
	// App and Level: the caller's level in that app, in the route's tenant, must be at least Level.
	App   string `json:"app,omitempty"`
	Level Level  `json:"level,omitempty"`
	// AltApp and AltLevel: a second app the route also answers (Supply: the Tea-Center), and the level there.
	AltApp   string `json:"altApp,omitempty"`
	AltLevel Level  `json:"altLevel,omitempty"`
	// Tenant routes carry {tenant} (a slug) in the path; the caller must be assigned to it.
	Tenant bool `json:"tenant,omitempty"`
	// RateLimited routes allow a few calls a minute per caller IP (sign-in).
	RateLimited bool `json:"rateLimited,omitempty"`
	// Idempotent writes are saved once per Idempotency-Key (internal/idem). Every write route
	// is Idempotent or Repeatable; the permission test checks it.
	SavedOnce bool `json:"idempotent,omitempty"`
	// Repeatable writes are harmless to repeat (signing out, a language, a signed address).
	SafeToRepeat bool `json:"repeatable,omitempty"`
	// ShutOutToo routes also answer someone signed in whom the app does not let in (/me, sign out,
	// their join code); never a tenant route.
	ShutOutToo bool `json:"shutOutToo,omitempty"`
}

var (
	Public   = Access{Public: true}
	SignedIn = Access{}
)

// App is a tenant route for callers with at least level in app: a guest reads, a member does the
// daily work, an admin manages.
func App(app string, level Level) Access { return Access{App: app, Level: level, Tenant: true} }

// Or lets a second app call the route too, with at least level there.
func (a Access) Or(app string, level Level) Access { a.AltApp, a.AltLevel = app, level; return a }

// LevelFor is the level the route needs from a caller in app; false: not that app's.
func (a Access) LevelFor(app string) (Level, bool) {
	switch {
	case app != "" && app == a.App:
		return a.Level, true
	case app != "" && app == a.AltApp:
		return a.AltLevel, true
	}
	return None, false
}

func (a Access) InTenant() Access    { a.Tenant = true; return a }
func (a Access) RateLimit() Access   { a.RateLimited = true; return a }
func (a Access) Idempotent() Access  { a.SavedOnce = true; return a }
func (a Access) Repeatable() Access  { a.SafeToRepeat = true; return a }
func (a Access) EvenShutOut() Access { a.ShutOutToo = true; return a }

// MarshalJSON names a signed-in route as such in the spec, rather than an empty object.
func (a Access) MarshalJSON() ([]byte, error) {
	type plain Access
	return json.Marshal(struct {
		plain
		SignedIn bool `json:"signedIn,omitempty"`
	}{plain(a), !a.Public})
}

const metadataKey = "access"

// Declare attaches a to op, and to the spec as x-access so the permission test reads every route's rule.
func Declare(op *huma.Operation, a Access) {
	if op.Metadata == nil {
		op.Metadata = map[string]any{}
	}
	op.Metadata[metadataKey] = a
	if op.Extensions == nil {
		op.Extensions = map[string]any{}
	}
	op.Extensions["x-access"] = a
}

// AccessOf is a route's declared Access.
func AccessOf(op *huma.Operation) (Access, bool) {
	a, ok := op.Metadata[metadataKey].(Access)
	return a, ok
}

// Level is what someone may do in one app of one tenant; each app offers only some (Levels).
type Level string

const (
	None   Level = ""
	Guest  Level = "guest"  // look only
	Member Level = "member" // use it
	VIP    Level = "vip"    // chat: a member with the VIP badge, in the VIP chat
	Admin  Level = "admin"  // manage it
)

// Levels is what each app offers; the UAC screens show only these, and Go refuses any other.
var Levels = map[string][]Level{
	"seller":     {Member},
	"backoffice": {Guest, Member, Admin},
	"center":     {Member, Admin},
	"chat":       {Member, VIP, Admin},
}

// Chat is the app shown inside the others: its routes are reached from any app's session, with
// the caller's chat level checked, not their level in the app around it.
const Chat = "chat"

// Center is the Tea-Center app (task 101): a sign-in app with no users.role fallback, so nobody
// has it until given it.
const Center = "center"

// GrantedLevel is someone's level in chat in one tenant: the owner always an admin, an
// inactive member none, else their row; never users.role, so nobody has one until given it.
func GrantedLevel(status string, owner bool, access string) Level {
	switch {
	case status != "active":
		return None
	case owner:
		return Admin
	default:
		return Level(access)
	}
}

// AtLeast reports whether l reaches want.
func (l Level) AtLeast(want Level) bool { return rank(l) >= rank(want) }

func rank(l Level) int { return slices.Index([]Level{None, Guest, Member, VIP, Admin}, l) }

// roleLevels is users.role read as levels, for anyone without a level row yet: everyone before
// the backfill, and people v1 adds while it runs. Goes when v1 retires.
var roleLevels = map[string]map[string]Level{
	"USER":  {"seller": Member},
	"ADMIN": {"seller": Member, "backoffice": Admin},
}

// LevelIn is someone's level in app in one tenant: the owner is always an admin, an inactive
// member has none, a level row decides, and with no row anywhere in the tenant, users.role.
func LevelIn(app string, m Membership) Level {
	switch {
	case m.Status != "active":
		return None
	case m.Owner:
		return Admin
	case m.HasLevels || app == Center:
		return Level(m.Access)
	default:
		return roleLevels[m.Role][app]
	}
}

// OldArea is what the backoffice's Tasks and Finance were before task 147, from the backoffice level:
// still sent and stored for one release, for phones on the old build and for going back a version.
func OldArea(office Level) Level {
	if office == Member {
		return Admin
	}
	return office
}

// Membership is what LevelIn reads about one person in one tenant.
type Membership struct {
	Status    string
	Owner     bool
	Access    string
	HasLevels bool
	Role      string
}

// Allowed reports whether a user may use app at all: some tenant gives them a level there (apps,
// from their level rows), or, with no rows at all, users.role does. Seller also turns away
// accounts not active. Anyone not allowed, someone new included, is ShutOut (task 111).
func Allowed(app, role, status string, apps []string) bool {
	in := slices.Contains(apps, app)
	// users.role still speaks for seller and backoffice until someone has a row in either.
	if !slices.ContainsFunc(apps, func(a string) bool { return a == "seller" || a == "backoffice" }) {
		in = in || roleLevels[role][app] != None
	}
	return in && (app != "seller" || status == "active")
}
